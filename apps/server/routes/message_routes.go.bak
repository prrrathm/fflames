package routes

import (
	"fflames-server/controllers"
	"net/http"
)

func SetupMessageRoutes(mux *http.ServeMux) {
	messageController := controllers.NewMessageController()

	// JSON API endpoints
	Handle(mux, "/api/messages", messageController.GetMessages)
	HandlePost(mux, "/api/message", messageController.AddMessage)

	// HTMX specific endpoints
	Handle(mux, "/htmx/messages", messageController.GetHTMXMessages)
	HandlePost(mux, "/htmx/add-message", messageController.AddHTMXMessage)
}
