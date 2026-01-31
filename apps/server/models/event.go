package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventCategory string

const (
	EventCategoryNavigation EventCategory = "navigation"
	EventCategoryEngagement EventCategory = "engagement"
	EventCategoryConversion EventCategory = "conversion"
	EventCategoryError      EventCategory = "error"
	EventCategorySystem     EventCategory = "system"
)

type Event struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SessionID string     `gorm:"type:text;not null;index" json:"session_id"` // Links to sessions.session_id
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	User      *User      `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL" json:"user,omitempty"`

	// Event identification
	EventName     string        `gorm:"type:text;not null;index" json:"event_name"`     // page_view, button_click, form_submit, etc.
	EventCategory EventCategory `gorm:"type:text;not null;index" json:"event_category"` // navigation, engagement, conversion, error

	// Context
	PageURL      string `gorm:"type:text;not null" json:"page_url"`
	PageTitle    string `gorm:"type:text" json:"page_title,omitempty"`
	ElementID    string `gorm:"type:text" json:"element_id,omitempty"` // for click events
	ElementClass string `gorm:"type:text" json:"element_class,omitempty"`

	// User info (denormalized for analytics queries)
	UserPhone string `gorm:"type:text" json:"user_phone,omitempty"`
	UserEmail string `gorm:"type:text" json:"user_email,omitempty"`

	// Event data - flexible properties
	Properties map[string]any `gorm:"type:jsonb;serializer:json;default:'{}'" json:"properties,omitempty"`

	// Timestamp
	CreatedAt time.Time `gorm:"not null;default:now();index:idx_events_created_at,sort:desc" json:"created_at"`
}

func (Event) TableName() string {
	return "tracking_events"
}

func (e *Event) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now()
	}
	return nil
}

// Common event names as constants
const (
	EventNamePageView      = "page_view"
	EventNameButtonClick   = "button_click"
	EventNameLinkClick     = "link_click"
	EventNameFormSubmit    = "form_submit"
	EventNameFormError     = "form_error"
	EventNameVideoPlay     = "video_play"
	EventNameVideoPause    = "video_pause"
	EventNameVideoComplete = "video_complete"
	EventNameSearch        = "search"
	EventNameLogin         = "login"
	EventNameLogout        = "logout"
	EventNameSignup        = "signup"
	EventNameError         = "error"
)
