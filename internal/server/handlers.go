package server

import (
	"encoding/json"
	"net/http"
	"runtime"

	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/limiter"
)

// SetupRoutes registers all the HTTP routes.
func SetupRoutes(mux *http.ServeMux, manager *limiter.AdaptiveManager, metrics *limiter.Metrics) {
	
	// Define the protected resource handler
	resourceHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success! You accessed the protected resource.\n"))
	})

	// Wrap the protected resource with the rate limit middleware
	rateLimiter := RateLimitMiddleware(manager)
	mux.Handle("/api/resource", rateLimiter(resourceHandler))

	// Define the public metrics JSON API
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		snapshot := metrics.Snapshot()
		
		// Fetch server memory usage
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		snapshot.MemoryMB = float64(m.Alloc) / 1024 / 1024
		
		json.NewEncoder(w).Encode(snapshot)
	})

	// Define a reset endpoint for demo purposes
	mux.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			metrics.Reset()
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	// Serve the beautiful web dashboard
	fs := http.FileServer(http.Dir("web"))
	mux.Handle("/dashboard/", http.StripPrefix("/dashboard/", fs))
}
