package routes

import (
	"fflames-server/config"
	pageconsts "fflames-server/consts/page"
	authroutes "fflames-server/routes/auth"
	dashroutes "fflames-server/routes/dash"
	"fflames-server/routes/helpers"
	pageroutes "fflames-server/routes/page"
	trackingroutes "fflames-server/routes/tracking"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	// Serve static files from the static directory
	fs := http.FileServer(http.Dir(config.AppConfig.StaticDir))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Setup route groups
	pageroutes.SetupRoutes(mux)
	// messageroutes.SetupRoutes(mux) // Temporarily disabled - requires models.Store
	authroutes.SetupRoutes(mux)
	dashroutes.SetupRoutes(mux)
	trackingroutes.SetupRoutes(mux)

	// Health check endpoint
	helpers.Handle(mux, pageconsts.HealthPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})
}
