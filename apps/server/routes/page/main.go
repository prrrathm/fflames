package page

import (
	pageconsts "fflames-server/consts/page"
	pagectrl "fflames-server/controllers/page"
	"fflames-server/routes/helpers"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux) {
	pageController := pagectrl.NewController()

	// Home page - use {$} to match only exact "/" path in Go 1.22+
	helpers.Handle(mux, pageconsts.HomePath, pageController.Home)
}
