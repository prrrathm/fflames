package page

import (
	"fflames-server/views"
	"net/http"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (pc *Controller) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := map[string]any{
		"Title": "Home",
	}

	views.RenderTemplate(w, "home.html", data)
}
