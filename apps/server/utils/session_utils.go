package utils

import (
	"net/http"

	"github.com/google/uuid"
)

func GenerateSessionId() string {
	sessionId := uuid.NewString()
	return sessionId
}

func EnsureSession(w http.ResponseWriter, r *http.Request) string {
	// Try to get the session cookie
	cookie, err := r.Cookie("sessionId")
	if err == nil && cookie.Value != "" {
		// Cookie exists → return its value
		return cookie.Value
	}

	// Cookie missing or invalid → generate a new session ID
	newSessionId := GenerateSessionId()

	// Set the new cookie for the client
	http.SetCookie(w, &http.Cookie{
		Name:     "sessionId",
		Value:    newSessionId,
		Path:     "/",                  // accessible for entire site
		HttpOnly: true,                 // JS cannot read it
		Secure:   true,                 // only HTTPS
		SameSite: http.SameSiteLaxMode, // CSRF protection
		MaxAge:   1800,                 // 1 hour
	})

	return newSessionId
}
