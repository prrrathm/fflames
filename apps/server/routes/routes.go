package routes

import (
	"fflames-server/config"
	"fflames-server/controllers"
	"fflames-server/middlewares"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	messageController := controllers.NewMessageController()
	pageController := controllers.NewPageController()

	// Serve static files from the static directory
	fs := http.FileServer(http.Dir(config.AppConfig.StaticDir))
	mux.Handle("/static/", middlewares.Logger(http.StripPrefix("/static/", fs)))

	// Home page
	mux.Handle("/", middlewares.Logger(http.HandlerFunc(pageController.Home)))

	// JSON API endpoints
	mux.Handle("/api/messages", middlewares.Logger(http.HandlerFunc(messageController.GetMessages)))
	mux.Handle("/api/message", middlewares.Logger(http.HandlerFunc(middlewares.MethodFilter(http.MethodPost, messageController.AddMessage))))

	// HTMX specific endpoints
	mux.Handle("/htmx/messages", middlewares.Logger(http.HandlerFunc(messageController.GetHTMXMessages)))
	mux.Handle("/htmx/add-message", middlewares.Logger(http.HandlerFunc(middlewares.MethodFilter(http.MethodPost, messageController.AddHTMXMessage))))

	// Health check endpoint
	mux.Handle("/health", middlewares.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})))
}
