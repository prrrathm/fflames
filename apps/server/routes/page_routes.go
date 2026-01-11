package routes

import (
	"fflames-server/controllers"
	"net/http"
)

func SetupPageRoutes(mux *http.ServeMux) {
	pageController := controllers.NewPageController()

	// Home page
	Handle(mux, "/", pageController.Home)
}
