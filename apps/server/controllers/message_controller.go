package controllers

import (
	"encoding/json"
	"fflames-server/models"
	"html"
	"net/http"
)

type MessageController struct{}

func NewMessageController() *MessageController {
	return &MessageController{}
}

// JSON API handlers
func (mc *MessageController) GetMessages(w http.ResponseWriter, r *http.Request) {
	messages := models.Store.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (mc *MessageController) AddMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Text == "" {
		http.Error(w, "Message text is required", http.StatusBadRequest)
		return
	}

	msg := models.Store.Add(req.Text)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(msg)
}

// HTMX handlers (return HTML fragments)
func (mc *MessageController) GetHTMXMessages(w http.ResponseWriter, r *http.Request) {
	messages := models.Store.GetAll()

	w.Header().Set("Content-Type", "text/html")

	for _, msg := range messages {
		w.Write([]byte(`<div class="message bg-white p-4 rounded-lg border-l-4 border-primary shadow-sm">
			<span class="timestamp block text-sm text-gray-500 font-semibold mb-1">` + msg.Timestamp.Format("15:04:05") + `</span>
			<span class="text block text-gray-800">` + html.EscapeString(msg.Text) + `</span>
		</div>`))
	}
}

func (mc *MessageController) AddHTMXMessage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	text := r.FormValue("message")
	if text == "" {
		http.Error(w, "Message is required", http.StatusBadRequest)
		return
	}

	msg := models.Store.Add(text)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`<div class="message bg-white p-4 rounded-lg border-l-4 border-primary shadow-sm">
		<span class="timestamp block text-sm text-gray-500 font-semibold mb-1">` + msg.Timestamp.Format("15:04:05") + `</span>
		<span class="text block text-gray-800">` + html.EscapeString(msg.Text) + `</span>
	</div>`))
}
