package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kalyankumarkonduru/polaris/internal/simulator"
	"github.com/kalyankumarkonduru/polaris/internal/store"
)

func main() {
	var (
		pattern     string
		speed       float64
		policyName  string
		namespace   string
		baseLoad    float64
		peakLoad    float64
		minReplicas int
		maxReplicas int
	)

	flag.StringVar(&pattern, "pattern", "daily", "Traffic pattern: daily, spike, ramp, weekend")
	flag.Float64Var(&speed, "speed", 50, "Simulation speed multiplier (e.g. 50 = 50x real-time)")
	flag.StringVar(&policyName, "policy", "demo-app", "ScalingPolicy name to simulate")
	flag.StringVar(&namespace, "namespace", "default", "Namespace for the simulated policy")
	flag.Float64Var(&baseLoad, "base-load", 10, "Base load value")
	flag.Float64Var(&peakLoad, "peak-load", 100, "Peak load value")
	flag.IntVar(&minReplicas, "min-replicas", 2, "Minimum replica count")
	flag.IntVar(&maxReplicas, "max-replicas", 20, "Maximum replica count")
	flag.Parse()

	es := store.NewMemoryEventStore()

	engine := simulator.NewEngine(simulator.EngineConfig{
		Pattern:     simulator.Pattern(pattern),
		PolicyName:  policyName,
		Namespace:   namespace,
		Speed:       speed,
		BaseLoad:    baseLoad,
		PeakLoad:    peakLoad,
		MinReplicas: int32(minReplicas),
		MaxReplicas: int32(maxReplicas),
	}, es)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		fmt.Println("\nShutting down simulator...")
		cancel()
	}()

	fmt.Printf("Polaris Traffic Simulator\n")
	fmt.Printf("  Pattern:  %s\n", pattern)
	fmt.Printf("  Speed:    %.0fx\n", speed)
	fmt.Printf("  Policy:   %s/%s\n", namespace, policyName)
	fmt.Printf("  Replicas: %d-%d\n", minReplicas, maxReplicas)
	fmt.Println()

	if err := engine.Run(ctx); err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Simulator error: %v\n", err)
		os.Exit(1)
	}
}
