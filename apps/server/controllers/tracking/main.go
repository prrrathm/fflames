package tracking

import (
	"encoding/json"
	"fflames-server/dto/tracking"
	"fflames-server/middleware"
	"fflames-server/models"
	eventRepo "fflames-server/repositories/event"
	sessionRepo "fflames-server/repositories/session"
	"fflames-server/utils/geo"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type Controller struct {
	sessionRepo *sessionRepo.Repository
	eventRepo   *eventRepo.Repository
}

func NewController() *Controller {
	return &Controller{
		sessionRepo: sessionRepo.NewRepository(),
		eventRepo:   eventRepo.NewRepository(),
	}
}

// InitSession handles session initialization from the client
func (c *Controller) InitSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := tracking.GetSessionData(ctx)
	if data == nil {
		http.Error(w, "Invalid request data", http.StatusBadRequest)
		return
	}

	// Extract client info from middleware context
	clientIP := middleware.GetClientIP(ctx)
	userAgent := middleware.GetUserAgent(ctx)
	deviceType, browser, os := middleware.ParseUserAgent(userAgent)

	// Perform geo lookup
	geoInfo := geo.Lookup(clientIP)

	// Create session record
	session := &models.Session{
		SessionID:    data.SessionID,
		IPAddress:    clientIP,
		UserAgent:    userAgent,
		DeviceType:   deviceType,
		Browser:      browser,
		OS:           os,
		FirstPageURL: data.FirstPageURL,
		Referrer:     data.Referrer,
		UTMSource:    data.UTMSource,
		UTMMedium:    data.UTMMedium,
		UTMCampaign:  data.UTMCampaign,
		Metadata:     data.Metadata,
		Status:       models.SessionStatusActive,
	}

	// Add geo data if available
	if geoInfo != nil {
		session.Country = geoInfo.Country
		session.CountryName = geoInfo.CountryName
		session.City = geoInfo.City
		session.Region = geoInfo.Region
		session.RegionCode = geoInfo.RegionCode
		session.Latitude = geoInfo.Latitude
		session.Longitude = geoInfo.Longitude
		session.Timezone = geoInfo.Timezone
	}

	// Upsert session (create if new, update activity if exists)
	if err := c.sessionRepo.UpsertSession(ctx, session); err != nil {
		http.Error(w, "Failed to initialize session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracking.InitSessionResponse{
		Success:   true,
		SessionID: data.SessionID,
		Message:   "Session initialized",
	})
}

// TrackEvent handles single event tracking
func (c *Controller) TrackEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := tracking.GetEventData(ctx)
	if data == nil {
		http.Error(w, "Invalid request data", http.StatusBadRequest)
		return
	}

	// Update session activity
	_ = c.sessionRepo.UpdateLastActivity(ctx, data.SessionID)

	// Create event record
	event := &models.Event{
		SessionID:     data.SessionID,
		EventName:     data.EventName,
		EventCategory: models.EventCategory(data.EventCategory),
		PageURL:       data.PageURL,
		PageTitle:     data.PageTitle,
		ElementID:     data.ElementID,
		ElementClass:  data.ElementClass,
		Properties:    data.Properties,
	}

	if err := c.eventRepo.CreateEvent(ctx, event); err != nil {
		http.Error(w, "Failed to track event", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracking.TrackEventResponse{
		Success: true,
		EventID: event.ID.String(),
	})
}

// TrackBatch handles batch event tracking
func (c *Controller) TrackBatch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := tracking.GetBatchEventData(ctx)
	if data == nil {
		http.Error(w, "Invalid request data", http.StatusBadRequest)
		return
	}

	// Update session activity
	_ = c.sessionRepo.UpdateLastActivity(ctx, data.SessionID)

	// Convert batch items to event models
	events := make([]*models.Event, 0, len(data.Events))
	for _, item := range data.Events {
		event := &models.Event{
			ID:            uuid.New(),
			SessionID:     data.SessionID,
			EventName:     item.EventName,
			EventCategory: models.EventCategory(item.EventCategory),
			PageURL:       item.PageURL,
			PageTitle:     item.PageTitle,
			ElementID:     item.ElementID,
			ElementClass:  item.ElementClass,
			Properties:    item.Properties,
		}

		// Use client timestamp if provided, otherwise use server time
		if item.Timestamp > 0 {
			event.CreatedAt = time.UnixMilli(item.Timestamp)
		} else {
			event.CreatedAt = time.Now()
		}

		events = append(events, event)
	}

	if err := c.eventRepo.CreateEvents(ctx, events); err != nil {
		http.Error(w, "Failed to track events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracking.TrackBatchResponse{
		Success:     true,
		EventsCount: len(events),
		Message:     "Events tracked successfully",
	})
}

// LinkUserToSession associates an authenticated user with the current session
func (c *Controller) LinkUserToSession(sessionID string, userID uuid.UUID) error {
	return c.sessionRepo.LinkUserToSession(nil, sessionID, userID)
}
