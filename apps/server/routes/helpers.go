package routes

import (
	"fflames-server/middlewares"
	"net/http"
)

// Handle registers a handler function for the given pattern with optional method filtering.
// If no method is specified, defaults to http.MethodGet.
// Usage:
//
//	Handle(mux, "/api/messages", handler)                     // GET only (default)
//	Handle(mux, "/api/messages", handler, http.MethodGet)     // GET only (explicit)
//	Handle(mux, "/api/message", handler, http.MethodPost)     // POST only
//	Handle(mux, "/api/resource", handler, http.MethodPut)     // PUT only
func Handle(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), method ...string) {
	m := http.MethodGet // default to GET
	if len(method) > 0 {
		m = method[0]
	}
	mux.Handle(pattern, http.HandlerFunc(middlewares.MethodFilter(m, handler)))
}

// HandlePost is a convenience wrapper for POST requests
func HandlePost(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request)) {
	Handle(mux, pattern, handler, http.MethodPost)
}

// HandleGet is a convenience wrapper for GET requests
func HandleGet(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request)) {
	Handle(mux, pattern, handler, http.MethodGet)
}

// HandlePut is a convenience wrapper for PUT requests
func HandlePut(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request)) {
	Handle(mux, pattern, handler, http.MethodPut)
}

// HandleDelete is a convenience wrapper for DELETE requests
func HandleDelete(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request)) {
	Handle(mux, pattern, handler, http.MethodDelete)
}

// HandlePatch is a convenience wrapper for PATCH requests
func HandlePatch(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request)) {
	Handle(mux, pattern, handler, http.MethodPatch)
}
