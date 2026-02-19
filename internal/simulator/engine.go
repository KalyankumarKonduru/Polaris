package simulator

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/kalyankumarkonduru/polaris/internal/store"
)

// Engine runs a time-compressed simulation that generates synthetic scaling events.
type Engine struct {
	generator  *Generator
	eventStore store.EventStore
	policyName string
	namespace  string
	speed      float64 // e.g. 50 means 50x real-time

	currentReplicas int32
	minReplicas     int32
	maxReplicas     int32
	baseLoad        float64
	peakLoad        float64

	// Optional callback to push state to the DemoServer.
	OnStateChange func(namespace, name string, current, desired int32, costPerHour float64)
}

// EngineConfig configures the simulation engine.
type EngineConfig struct {
	Pattern    Pattern
	PolicyName string
	Namespace  string
	Speed      float64
	BaseLoad   float64
	PeakLoad   float64
	MinReplicas int32
	MaxReplicas int32
}

// NewEngine creates a new simulation engine.
func NewEngine(cfg EngineConfig, es store.EventStore) *Engine {
	if cfg.BaseLoad == 0 {
		cfg.BaseLoad = 10
	}
	if cfg.PeakLoad == 0 {
		cfg.PeakLoad = 100
	}
	if cfg.MinReplicas == 0 {
		cfg.MinReplicas = 2
	}
	if cfg.MaxReplicas == 0 {
		cfg.MaxReplicas = 20
	}
	if cfg.Speed == 0 {
		cfg.Speed = 50
	}
	if cfg.Namespace == "" {
		cfg.Namespace = "default"
	}

	return &Engine{
		generator:       NewGenerator(cfg.Pattern, cfg.BaseLoad, cfg.PeakLoad),
		eventStore:      es,
		policyName:      cfg.PolicyName,
		namespace:       cfg.Namespace,
		speed:           cfg.Speed,
		currentReplicas: cfg.MinReplicas,
		minReplicas:     cfg.MinReplicas,
		maxReplicas:     cfg.MaxReplicas,
		baseLoad:        cfg.BaseLoad,
		peakLoad:        cfg.PeakLoad,
	}
}

// Run starts the simulation loop. It generates one data point per simulated minute.
// At 50x speed, one real second = 50 simulated seconds.
// The simulation runs until the context is cancelled.
func (e *Engine) Run(ctx context.Context) error {
	// Interval between ticks in real time.
	// Each tick advances 1 simulated minute.
	// At 50x speed: 1 simulated minute = 60/50 = 1.2 real seconds.
	tickInterval := time.Duration(float64(time.Minute) / e.speed)

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	simTime := time.Now()
	eventSeq := 0

	log.Printf("[simulator] starting: pattern=%s speed=%.0fx policy=%s/%s",
		e.generator.pattern, e.speed, e.namespace, e.policyName)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[simulator] stopped")
			return ctx.Err()
		case <-ticker.C:
			simTime = simTime.Add(time.Minute)
			hour := float64(simTime.Hour()) + float64(simTime.Minute())/60.0
			dayOfWeek := int(simTime.Weekday())

			load := e.generator.Value(hour, dayOfWeek)
			desiredReplicas := e.computeDesiredReplicas(load)

			if desiredReplicas != e.currentReplicas {
				eventSeq++
				predictedLoad := load * 1.1
				costPerHour := float64(desiredReplicas) * 0.035 // $0.035/replica/hour

				event := store.ScalingEvent{
					ID:              fmt.Sprintf("sim-%s-%d", e.policyName, eventSeq),
					PolicyName:      e.policyName,
					PolicyNamespace: e.namespace,
					Timestamp:       simTime,
					FromReplicas:    e.currentReplicas,
					ToReplicas:      desiredReplicas,
					Reason:          fmt.Sprintf("load=%.1f replicas=%d->%d", load, e.currentReplicas, desiredReplicas),
					SignalValues: map[string]float64{
						"cpu_utilization": load,
						"rps":             load * 15,
					},
					PredictedLoad: &predictedLoad,
					CostPerHour:   &costPerHour,
				}

				if err := e.eventStore.RecordEvent(ctx, event); err != nil {
					log.Printf("[simulator] error recording event: %v", err)
				}

				log.Printf("[simulator] %s: replicas %d->%d (load=%.1f, hour=%.1f)",
					simTime.Format("Mon 15:04"), e.currentReplicas, desiredReplicas, load, hour)

				if e.OnStateChange != nil {
					e.OnStateChange(e.namespace, e.policyName, desiredReplicas, desiredReplicas, costPerHour)
				}
				e.currentReplicas = desiredReplicas
			}
		}
	}
}

func (e *Engine) computeDesiredReplicas(load float64) int32 {
	// Linear mapping: baseLoad → minReplicas, peakLoad → maxReplicas
	loadRange := e.peakLoad - e.baseLoad
	replicaRange := float64(e.maxReplicas - e.minReplicas)
	if loadRange <= 0 {
		return e.minReplicas
	}
	fraction := (load - e.baseLoad) / loadRange
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	desired := int32(float64(e.minReplicas) + fraction*replicaRange + 0.5) // round
	if desired < e.minReplicas {
		desired = e.minReplicas
	}
	if desired > e.maxReplicas {
		desired = e.maxReplicas
	}
	return desired
}
