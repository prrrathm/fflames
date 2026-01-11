package routes

import (
	"fflames-server/config"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	// Serve static files from the static directory
	fs := http.FileServer(http.Dir(config.AppConfig.StaticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Setup route groups
	SetupPageRoutes(mux)
	SetupMessageRoutes(mux)
	SetupAuthRoutes(mux)
	SetupDASHRoutes(mux)

	// Health check endpoint
	Handle(mux, "/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
}
