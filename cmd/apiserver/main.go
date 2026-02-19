package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	autoscalingv1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"github.com/kalyankumarkonduru/polaris/internal/apiserver"
)

func main() {
	var (
		listenAddr string
		dbDSN      string
	)
	flag.StringVar(&listenAddr, "listen", ":9090", "gRPC listen address")
	flag.StringVar(&dbDSN, "db-dsn", "", "PostgreSQL connection string (optional)")
	flag.Parse()

	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(autoscalingv1alpha1.AddToScheme(scheme))

	cfg := ctrl.GetConfigOrDie()
	k8sClient, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create kubernetes client: %v\n", err)
		os.Exit(1)
	}

	srv := apiserver.NewServer(k8sClient, nil)

	grpcServer := grpc.NewServer()
	pb.RegisterPolarisServiceServer(grpcServer, srv)

	// Health check
	healthSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthSrv)
	healthSrv.SetServingStatus("polaris.v1.PolarisService", grpc_health_v1.HealthCheckResponse_SERVING)

	// Reflection for tools like grpcurl
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", listenAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to listen on %s: %v\n", listenAddr, err)
		os.Exit(1)
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		fmt.Println("Shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	fmt.Printf("Polaris API server listening on %s\n", listenAddr)
	if err := grpcServer.Serve(lis); err != nil {
		fmt.Fprintf(os.Stderr, "gRPC server error: %v\n", err)
		os.Exit(1)
	}

	_ = dbDSN // Reserved for future PostgreSQL event store integration
}
