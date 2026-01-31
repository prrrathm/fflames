package tracking

import "context"

type contextKey string

const (
	sessionDataKey contextKey = "sessionData"
	eventDataKey   contextKey = "eventData"
	batchEventKey  contextKey = "batchEventData"
)

// InitSessionRequest is sent by the client to initialize/register a session
type InitSessionRequest struct {
	SessionID    string         `json:"session_id" validate:"required"` // CLIENT-GENERATED: SESSION-DATE-TIME-UUID
	FirstPageURL string         `json:"first_page_url" validate:"required"`
	Referrer     string         `json:"referrer,omitempty"`
	UTMSource    string         `json:"utm_source,omitempty"`
	UTMMedium    string         `json:"utm_medium,omitempty"`
	UTMCampaign  string         `json:"utm_campaign,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// InitSessionResponse is returned after session initialization
type InitSessionResponse struct {
	Success   bool   `json:"success"`
	SessionID string `json:"session_id"`
	Message   string `json:"message,omitempty"`
}

// TrackEventRequest is sent by the client to track a single event
type TrackEventRequest struct {
	SessionID     string         `json:"session_id" validate:"required"`
	EventName     string         `json:"event_name" validate:"required"`
	EventCategory string         `json:"event_category" validate:"required"`
	PageURL       string         `json:"page_url" validate:"required"`
	PageTitle     string         `json:"page_title,omitempty"`
	ElementID     string         `json:"element_id,omitempty"`
	ElementClass  string         `json:"element_class,omitempty"`
	Properties    map[string]any `json:"properties,omitempty"`
}

// TrackEventResponse is returned after tracking an event
type TrackEventResponse struct {
	Success bool   `json:"success"`
	EventID string `json:"event_id,omitempty"`
	Message string `json:"message,omitempty"`
}

// TrackBatchRequest is sent by the client to track multiple events at once
type TrackBatchRequest struct {
	SessionID string           `json:"session_id" validate:"required"`
	Events    []BatchEventItem `json:"events" validate:"required,min=1,max=100"`
}

// BatchEventItem represents a single event in a batch request
type BatchEventItem struct {
	EventName     string         `json:"event_name" validate:"required"`
	EventCategory string         `json:"event_category" validate:"required"`
	PageURL       string         `json:"page_url" validate:"required"`
	PageTitle     string         `json:"page_title,omitempty"`
	ElementID     string         `json:"element_id,omitempty"`
	ElementClass  string         `json:"element_class,omitempty"`
	Properties    map[string]any `json:"properties,omitempty"`
	Timestamp     int64          `json:"timestamp,omitempty"` // Unix timestamp in milliseconds
}

// TrackBatchResponse is returned after tracking a batch of events
type TrackBatchResponse struct {
	Success     bool   `json:"success"`
	EventsCount int    `json:"events_count"`
	Message     string `json:"message,omitempty"`
}

// Context helpers

func SetSessionData(ctx context.Context, data *InitSessionRequest) context.Context {
	return context.WithValue(ctx, sessionDataKey, data)
}

func GetSessionData(ctx context.Context) *InitSessionRequest {
	data, _ := ctx.Value(sessionDataKey).(*InitSessionRequest)
	return data
}

func SetEventData(ctx context.Context, data *TrackEventRequest) context.Context {
	return context.WithValue(ctx, eventDataKey, data)
}

func GetEventData(ctx context.Context) *TrackEventRequest {
	data, _ := ctx.Value(eventDataKey).(*TrackEventRequest)
	return data
}

func SetBatchEventData(ctx context.Context, data *TrackBatchRequest) context.Context {
	return context.WithValue(ctx, batchEventKey, data)
}

func GetBatchEventData(ctx context.Context) *TrackBatchRequest {
	data, _ := ctx.Value(batchEventKey).(*TrackBatchRequest)
	return data
}
