package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"github.com/kalyankumarkonduru/polaris/internal/apiserver"
	"github.com/kalyankumarkonduru/polaris/internal/dashboard"
	"github.com/kalyankumarkonduru/polaris/internal/gateway"
	"github.com/kalyankumarkonduru/polaris/internal/simulator"
	"github.com/kalyankumarkonduru/polaris/internal/store"
)

func main() {
	var (
		dashboardAddr string
		grpcAddr      string
		gatewayAddr   string
		pattern       string
		speed         float64
	)
	flag.StringVar(&dashboardAddr, "dashboard-addr", ":3000", "Dashboard listen address")
	flag.StringVar(&grpcAddr, "grpc-addr", ":9090", "gRPC listen address")
	flag.StringVar(&gatewayAddr, "gateway-addr", ":8091", "REST gateway listen address")
	flag.StringVar(&pattern, "pattern", "daily", "Traffic pattern: daily, spike, ramp, weekend")
	flag.Float64Var(&speed, "speed", 50, "Simulation speed multiplier")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Signal handling
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		fmt.Println("\nShutting down all-in-one demo...")
		cancel()
	}()

	// 1. In-memory event store
	eventStore := store.NewMemoryEventStore()

	// 2. Start gRPC API server (demo mode — no Kubernetes required)
	grpcSrv := grpc.NewServer()
	apiSrv := apiserver.NewDemoServer(eventStore)
	pb.RegisterPolarisServiceServer(grpcSrv, apiSrv)
	reflection.Register(grpcSrv)

	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to listen on %s: %v\n", grpcAddr, err)
		os.Exit(1)
	}
	go func() {
		log.Printf("[grpc] listening on %s", grpcAddr)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			log.Printf("[grpc] server error: %v", err)
		}
	}()
	go func() {
		<-ctx.Done()
		grpcSrv.GracefulStop()
	}()

	// 3. Start REST gateway (connects to local gRPC)
	gw, err := gateway.NewServer(gatewayAddr, "localhost"+grpcAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create gateway: %v\n", err)
		os.Exit(1)
	}
	go func() {
		log.Printf("[gateway] listening on %s", gatewayAddr)
		if err := gw.Start(); err != nil && ctx.Err() == nil {
			log.Printf("[gateway] error: %v", err)
		}
	}()
	go func() {
		<-ctx.Done()
		gw.Shutdown(ctx)
	}()

	// 4. Start dashboard with direct API handler (no reverse proxy needed)
	conn, err := grpc.NewClient("localhost"+grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to gRPC: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	grpcClient := pb.NewPolarisServiceClient(conn)
	gwForDashboard := gateway.NewServerWithClient("", grpcClient)

	dashSrv, err := dashboard.NewServerWithHandler(dashboardAddr, gwForDashboard.Handler())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create dashboard: %v\n", err)
		os.Exit(1)
	}
	go func() {
		log.Printf("[dashboard] listening on %s", dashboardAddr)
		if err := dashSrv.Start(); err != nil && ctx.Err() == nil {
			log.Printf("[dashboard] error: %v", err)
		}
	}()
	go func() {
		<-ctx.Done()
		dashSrv.Shutdown(ctx)
	}()

	// 5. Start traffic simulator
	engine := simulator.NewEngine(simulator.EngineConfig{
		Pattern:     simulator.Pattern(pattern),
		PolicyName:  "demo-app",
		Namespace:   "default",
		Speed:       speed,
		BaseLoad:    10,
		PeakLoad:    100,
		MinReplicas: 2,
		MaxReplicas: 20,
	}, eventStore)
	engine.OnStateChange = apiSrv.UpdatePolicyState

	go func() {
		engine.Run(ctx)
	}()

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("  Polaris All-in-One Demo")
	fmt.Println("========================================")
	fmt.Printf("  Dashboard:  http://localhost%s\n", dashboardAddr)
	fmt.Printf("  REST API:   http://localhost%s\n", gatewayAddr)
	fmt.Printf("  gRPC:       localhost%s\n", grpcAddr)
	fmt.Printf("  Pattern:    %s @ %.0fx speed\n", pattern, speed)
	fmt.Println("========================================")
	fmt.Println()

	<-ctx.Done()
	log.Println("All-in-one demo stopped.")
}
