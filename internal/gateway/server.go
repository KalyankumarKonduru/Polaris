package gateway

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	pb "github.com/kalyankumarkonduru/polaris/gen/polaris/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Server is the REST API gateway that proxies to the gRPC PolarisService.
type Server struct {
	httpServer *http.Server
	grpcConn   *grpc.ClientConn
}

// NewServer creates a gateway server that connects to the gRPC backend at grpcAddr
// and listens for HTTP requests on listenAddr.
func NewServer(listenAddr, grpcAddr string) (*Server, error) {
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial gRPC server at %s: %w", grpcAddr, err)
	}

	client := pb.NewPolarisServiceClient(conn)
	handler := NewHandler(client)
	mux := buildMux(handler)

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      LoggingMiddleware(CORSMiddleware(mux)),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{httpServer: srv, grpcConn: conn}, nil
}

// NewServerWithClient creates a gateway server using an existing gRPC client.
// This is used in all-in-one mode where we already have a gRPC connection.
func NewServerWithClient(listenAddr string, client pb.PolarisServiceClient) *Server {
	handler := NewHandler(client)
	mux := buildMux(handler)

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      LoggingMiddleware(CORSMiddleware(mux)),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{httpServer: srv}
}

// Handler returns the HTTP handler for embedding into other servers.
func (s *Server) Handler() http.Handler {
	return s.httpServer.Handler
}

func buildMux(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/policies", func(w http.ResponseWriter, r *http.Request) {
		// Exact match for /api/v1/policies (no trailing path)
		if r.URL.Path != "/api/v1/policies" && r.URL.Path != "/api/v1/policies/" {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.ListPolicies(w, r)
		case http.MethodPost:
			h.CreatePolicy(w, r)
		default:
			w.Header().Set("Allow", "GET, POST, OPTIONS")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/v1/policies/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/v1/policies/")
		parts := strings.Split(path, "/")

		if len(parts) == 1 && parts[0] != "" {
			// /api/v1/policies/{name}
			switch r.Method {
			case http.MethodGet:
				h.GetPolicy(w, r)
			case http.MethodPut:
				h.UpdatePolicy(w, r)
			case http.MethodDelete:
				h.DeletePolicy(w, r)
			default:
				w.Header().Set("Allow", "GET, PUT, DELETE, OPTIONS")
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		if len(parts) == 2 {
			switch parts[1] {
			case "state":
				if r.Method == http.MethodGet {
					h.GetScalingState(w, r)
				} else {
					http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				}
			case "history":
				if r.Method == http.MethodGet {
					h.GetScalingHistory(w, r)
				} else {
					http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				}
			case "override":
				if r.Method == http.MethodPost {
					h.TriggerOverride(w, r)
				} else {
					http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				}
			default:
				http.NotFound(w, r)
			}
			return
		}

		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/v1/webhooks/alertmanager", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.AlertmanagerWebhook(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// Start begins serving HTTP requests.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.grpcConn != nil {
		s.grpcConn.Close()
	}
	return s.httpServer.Shutdown(ctx)
}
