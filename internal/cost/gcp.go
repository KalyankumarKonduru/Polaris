package cost

import (
	"context"
	"fmt"
	"math"
	"sort"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// nodePool represents a simulated GKE node pool with pricing metadata.
type nodePool struct {
	Name              string
	MachineType       string
	IsSpot            bool
	VCPUs             int
	MemoryGB          int
	CostPerHour       float64
	AvailableCapacity int32
}

// GCPCostOptimizer provides cost-aware node pool ranking using simulated GKE data.
// In production this would query the GCP Billing API and GKE node pool endpoints;
// for this portfolio project the pools and pricing are hardcoded to realistic values.
type GCPCostOptimizer struct {
	projectID      string
	zone           string
	costPerReplica float64
	pools          []nodePool
}

var _ CostOptimizer = (*GCPCostOptimizer)(nil)

// NewGCPCostOptimizer creates a GCPCostOptimizer with simulated GKE node pools.
// costPerReplica is the estimated hourly cost for a single replica of the workload.
func NewGCPCostOptimizer(projectID, zone string, costPerReplica float64) *GCPCostOptimizer {
	return &GCPCostOptimizer{
		projectID:      projectID,
		zone:           zone,
		costPerReplica: costPerReplica,
		pools: []nodePool{
			{
				Name:              "default-e2-std4",
				MachineType:       "e2-standard-4",
				IsSpot:            false,
				VCPUs:             4,
				MemoryGB:          16,
				CostPerHour:       0.134,
				AvailableCapacity: 10,
			},
			{
				Name:              "default-e2-std8",
				MachineType:       "e2-standard-8",
				IsSpot:            false,
				VCPUs:             8,
				MemoryGB:          32,
				CostPerHour:       0.268,
				AvailableCapacity: 5,
			},
			{
				Name:              "spot-n2-std4",
				MachineType:       "n2-standard-4",
				IsSpot:            true,
				VCPUs:             4,
				MemoryGB:          16,
				CostPerHour:       0.040,
				AvailableCapacity: 8,
			},
			{
				Name:              "spot-n2-std8",
				MachineType:       "n2-standard-8",
				IsSpot:            true,
				VCPUs:             8,
				MemoryGB:          32,
				CostPerHour:       0.080,
				AvailableCapacity: 3,
			},
		},
	}
}

// RankNodePools returns simulated GKE node pools ranked by cost efficiency.
//
// Scoring formula per pool:
//
//	base_score = cost_per_vcpu / (1 + available_capacity_ratio)
//
// where available_capacity_ratio = available_capacity / max_capacity (capped at 1.0).
// A lower base_score is better (cheaper per unit with more room).
//
// When config.PreferSpot is true and a spot pool still has capacity and the
// current spot percentage is below config.MaxSpotPercentage, the pool receives
// a 50% score reduction (boost) to prefer it over on-demand equivalents.
func (g *GCPCostOptimizer) RankNodePools(ctx context.Context, config v1alpha1.CostOptimizationConfig) ([]NodePoolRanking, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context cancelled before ranking node pools: %w", err)
	}

	const maxCapacity float64 = 20 // simulated maximum capacity per pool

	rankings := make([]NodePoolRanking, 0, len(g.pools))
	for _, p := range g.pools {
		costPerVCPU := p.CostPerHour / float64(p.VCPUs)
		costPerGBMem := p.CostPerHour / float64(p.MemoryGB)

		capacityRatio := math.Min(float64(p.AvailableCapacity)/maxCapacity, 1.0)
		score := costPerVCPU / (1.0 + capacityRatio)

		// Boost spot pools when the caller prefers spot and the pool qualifies.
		if config.PreferSpot && p.IsSpot && p.AvailableCapacity > 0 {
			spotPct := config.MaxSpotPercentage
			if spotPct <= 0 {
				spotPct = 50 // default from CRD
			}
			// Only boost if we haven't exceeded the spot percentage cap.
			// In a real system this would inspect current spot utilization;
			// here we assume we're below the cap when capacity is available.
			if spotPct > 0 {
				score *= 0.5
			}
		}

		rankings = append(rankings, NodePoolRanking{
			Name:              p.Name,
			MachineType:       p.MachineType,
			IsSpot:            p.IsSpot,
			CostPerVCPU:       costPerVCPU,
			CostPerGBMemory:   costPerGBMem,
			AvailableCapacity: p.AvailableCapacity,
			Score:             score,
		})
	}

	// Sort ascending by score — lower score means more cost-efficient.
	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].Score < rankings[j].Score
	})

	return rankings, nil
}

// EstimateCost returns the estimated hourly cost for running the given number
// of replicas. The deployment parameter is accepted for future per-workload
// cost modelling but currently the estimate is: replicas * costPerReplica.
func (g *GCPCostOptimizer) EstimateCost(ctx context.Context, replicas int32, deployment string) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("context cancelled before estimating cost: %w", err)
	}
	if replicas < 0 {
		return 0, fmt.Errorf("replica count must be non-negative, got %d", replicas)
	}
	return float64(replicas) * g.costPerReplica, nil
}
