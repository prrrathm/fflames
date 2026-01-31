package helpers

import (
	"net/http"
)

// Middleware is a function that wraps an http.HandlerFunc with additional behavior.
type Middleware func(http.HandlerFunc) http.HandlerFunc

// Handle registers a handler function for the given pattern with optional method filtering
// and an optional validation middleware.
// If no method is specified, defaults to http.MethodGet.
// Usage:
//
//	Handle(mux, "/api/messages", handler)                                    // GET, no validation
//	Handle(mux, "/api/messages", handler, http.MethodGet)                   // GET, no validation
//	Handle(mux, "/api/message", handler, http.MethodPost)                   // POST, no validation
//	Handle(mux, "/api/message", handler, http.MethodPost, validateMiddleware) // POST, with validation
func Handle(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), opts ...any) {
	m := http.MethodGet // default to GET
	var validator Middleware

	for _, opt := range opts {
		switch v := opt.(type) {
		case string:
			m = v
		case Middleware:
			validator = v
		}
	}

	finalHandler := handler
	if validator != nil {
		finalHandler = validator(handler)
	}

	// Use Go 1.22+ method-based routing: "METHOD /path"
	fullPattern := m + " " + pattern
	mux.HandleFunc(fullPattern, finalHandler)
}

// HandlePost is a convenience wrapper for POST requests
func HandlePost(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), validator ...Middleware) {
	var opts []any
	opts = append(opts, http.MethodPost)
	if len(validator) > 0 {
		opts = append(opts, validator[0])
	}
	Handle(mux, pattern, handler, opts...)
}

// HandleGet is a convenience wrapper for GET requests
func HandleGet(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), validator ...Middleware) {
	var opts []any
	opts = append(opts, http.MethodGet)
	if len(validator) > 0 {
		opts = append(opts, validator[0])
	}
	Handle(mux, pattern, handler, opts...)
}

// HandlePut is a convenience wrapper for PUT requests
func HandlePut(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), validator ...Middleware) {
	var opts []any
	opts = append(opts, http.MethodPut)
	if len(validator) > 0 {
		opts = append(opts, validator[0])
	}
	Handle(mux, pattern, handler, opts...)
}

// HandleDelete is a convenience wrapper for DELETE requests
func HandleDelete(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), validator ...Middleware) {
	var opts []any
	opts = append(opts, http.MethodDelete)
	if len(validator) > 0 {
		opts = append(opts, validator[0])
	}
	Handle(mux, pattern, handler, opts...)
}

// HandlePatch is a convenience wrapper for PATCH requests
func HandlePatch(mux *http.ServeMux, pattern string, handler func(http.ResponseWriter, *http.Request), validator ...Middleware) {
	var opts []any
	opts = append(opts, http.MethodPatch)
	if len(validator) > 0 {
		opts = append(opts, validator[0])
	}
	Handle(mux, pattern, handler, opts...)
}
