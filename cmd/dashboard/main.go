package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kalyankumarkonduru/polaris/internal/dashboard"
)

func main() {
	var (
		listenAddr string
		apiURL     string
	)
	flag.StringVar(&listenAddr, "listen", ":3000", "Dashboard listen address")
	flag.StringVar(&apiURL, "api-url", "http://localhost:8091", "REST API gateway URL")
	flag.Parse()

	srv, err := dashboard.NewServer(listenAddr, apiURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create dashboard server: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		fmt.Println("Shutting down dashboard...")
		cancel()
		srv.Shutdown(ctx)
	}()

	fmt.Printf("Polaris Dashboard: http://localhost%s\n", listenAddr)
	if err := srv.Start(); err != nil && ctx.Err() == nil {
		fmt.Fprintf(os.Stderr, "Dashboard error: %v\n", err)
		os.Exit(1)
	}
}
