package tracking

import (
	"encoding/json"
	"errors"
	trackingdto "fflames-server/dto/tracking"
	"fflames-server/routes/helpers"
	"net/http"
	"regexp"
)

// Session ID format: SESSION-YYYYMMDD-HHMMSS-xxxxxxxx
var sessionIDRegex = regexp.MustCompile(`^SESSION-\d{8}-\d{6}-[a-f0-9]{8}$`)

// ValidateInitSession validates the session initialization request
func ValidateInitSession() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data, err := validateInitSessionRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := trackingdto.SetSessionData(r.Context(), data)
			next(w, r.WithContext(ctx))
		}
	}
}

// ValidateTrackEvent validates the event tracking request
func ValidateTrackEvent() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data, err := validateTrackEventRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := trackingdto.SetEventData(r.Context(), data)
			next(w, r.WithContext(ctx))
		}
	}
}

// ValidateTrackBatch validates the batch event tracking request
func ValidateTrackBatch() helpers.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			data, err := validateTrackBatchRequest(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := trackingdto.SetBatchEventData(r.Context(), data)
			next(w, r.WithContext(ctx))
		}
	}
}

func validateInitSessionRequest(r *http.Request) (*trackingdto.InitSessionRequest, error) {
	var req trackingdto.InitSessionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, errors.New("invalid request body")
	}

	if req.SessionID == "" {
		return nil, errors.New("session_id is required")
	}

	if !sessionIDRegex.MatchString(req.SessionID) {
		return nil, errors.New("invalid session_id format (expected: SESSION-YYYYMMDD-HHMMSS-xxxxxxxx)")
	}

	if req.FirstPageURL == "" {
		return nil, errors.New("first_page_url is required")
	}

	return &req, nil
}

func validateTrackEventRequest(r *http.Request) (*trackingdto.TrackEventRequest, error) {
	var req trackingdto.TrackEventRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, errors.New("invalid request body")
	}

	if req.SessionID == "" {
		return nil, errors.New("session_id is required")
	}

	if req.EventName == "" {
		return nil, errors.New("event_name is required")
	}

	if req.EventCategory == "" {
		return nil, errors.New("event_category is required")
	}

	if !isValidEventCategory(req.EventCategory) {
		return nil, errors.New("invalid event_category (must be: navigation, engagement, conversion, error, system)")
	}

	if req.PageURL == "" {
		return nil, errors.New("page_url is required")
	}

	return &req, nil
}

func validateTrackBatchRequest(r *http.Request) (*trackingdto.TrackBatchRequest, error) {
	var req trackingdto.TrackBatchRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, errors.New("invalid request body")
	}

	if req.SessionID == "" {
		return nil, errors.New("session_id is required")
	}

	if len(req.Events) == 0 {
		return nil, errors.New("events array is required and cannot be empty")
	}

	if len(req.Events) > 100 {
		return nil, errors.New("maximum 100 events per batch")
	}

	// Validate each event in the batch
	for i, event := range req.Events {
		if event.EventName == "" {
			return nil, errors.New("event_name is required for all events")
		}
		if event.EventCategory == "" {
			return nil, errors.New("event_category is required for all events")
		}
		if !isValidEventCategory(event.EventCategory) {
			return nil, errors.New("invalid event_category in event " + string(rune(i)))
		}
		if event.PageURL == "" {
			return nil, errors.New("page_url is required for all events")
		}
	}

	return &req, nil
}

func isValidEventCategory(category string) bool {
	validCategories := map[string]bool{
		"navigation": true,
		"engagement": true,
		"conversion": true,
		"error":      true,
		"system":     true,
	}
	return validCategories[category]
}
