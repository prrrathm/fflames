package controllers

import (
	"fflames-server/views"
	"net/http"
)

type PageController struct{}

func NewPageController() *PageController {
	return &PageController{}
}

// Home renders the home page
func (pc *PageController) Home(w http.ResponseWriter, r *http.Request) {
	// Only serve home page for root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := map[string]interface{}{
		"Title": "Home",
	}

	views.RenderTemplate(w, "home.html", data)
}
