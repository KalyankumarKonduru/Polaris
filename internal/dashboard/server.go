package dashboard

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

//go:embed static/*
var staticFS embed.FS

// Server serves the Next.js static export and reverse proxies API requests.
type Server struct {
	httpServer *http.Server
}

// NewServer creates a dashboard server that serves the embedded static files
// and proxies /api/* requests to the gateway at apiURL.
func NewServer(listenAddr, apiURL string) (*Server, error) {
	target, err := url.Parse(apiURL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	mux := http.NewServeMux()

	// Proxy API requests to the gateway
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		// Add CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	// Serve static files from the embedded filesystem
	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	fileServer := http.FileServer(http.FS(subFS))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// For SPA routing: try the file first, then fall back to index.html
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		// Try to open the file
		if _, err := fs.Stat(subFS, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		// Try with trailing index.html (Next.js static export uses directories)
		if !strings.HasSuffix(path, "/") {
			path = path + "/"
		}
		indexPath := path + "index.html"
		if _, err := fs.Stat(subFS, indexPath); err == nil {
			r.URL.Path = "/" + indexPath
			fileServer.ServeHTTP(w, r)
			return
		}

		// Fall back to root index.html for SPA routing
		r.URL.Path = "/index.html"
		fileServer.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{httpServer: srv}, nil
}

// NewServerWithHandler creates a dashboard server using a provided API handler
// instead of reverse proxying. Used in all-in-one mode.
func NewServerWithHandler(listenAddr string, apiHandler http.Handler) (*Server, error) {
	mux := http.NewServeMux()

	// Route API to the provided handler
	mux.Handle("/api/", apiHandler)

	// Serve static files
	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	fileServer := http.FileServer(http.FS(subFS))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		if _, err := fs.Stat(subFS, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		if !strings.HasSuffix(path, "/") {
			path = path + "/"
		}
		indexPath := path + "index.html"
		if _, err := fs.Stat(subFS, indexPath); err == nil {
			r.URL.Path = "/" + indexPath
			fileServer.ServeHTTP(w, r)
			return
		}

		r.URL.Path = "/index.html"
		fileServer.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:         listenAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{httpServer: srv}, nil
}

// Start begins serving HTTP requests.
func (s *Server) Start() error {
	log.Printf("[dashboard] serving on %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
