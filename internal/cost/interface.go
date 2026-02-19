package cost

import (
	"context"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// NodePoolRanking scores a node pool for cost-aware placement.
type NodePoolRanking struct {
	Name              string
	MachineType       string
	IsSpot            bool
	CostPerVCPU       float64
	CostPerGBMemory   float64
	AvailableCapacity int32
	Score             float64
}

// CostOptimizer provides cost-aware node pool selection for GCP/GKE.
type CostOptimizer interface {
	// RankNodePools returns node pools ranked by cost efficiency.
	RankNodePools(ctx context.Context, config v1alpha1.CostOptimizationConfig) ([]NodePoolRanking, error)
	// EstimateCost returns the estimated hourly cost for a given replica count.
	EstimateCost(ctx context.Context, replicas int32, deployment string) (float64, error)
}
