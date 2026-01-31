package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SessionStatus string

const (
	SessionStatusActive  SessionStatus = "active"
	SessionStatusExpired SessionStatus = "expired"
	SessionStatusEnded   SessionStatus = "ended"
)

type Session struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	SessionID string     `gorm:"type:text;uniqueIndex;not null" json:"session_id"` // Client-generated: SESSION-DATE-TIME-UUID
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	User      *User      `gorm:"foreignKey:UserID;constraint:OnDelete:SET NULL" json:"user,omitempty"`

	// Device & Client Info
	IPAddress  string `gorm:"type:text" json:"ip_address"`
	UserAgent  string `gorm:"type:text" json:"user_agent"`
	DeviceType string `gorm:"type:text" json:"device_type"` // mobile, tablet, desktop
	Browser    string `gorm:"type:text" json:"browser"`
	OS         string `gorm:"type:text" json:"os"`

	// Geolocation (from IP)
	Country     string  `gorm:"type:text" json:"country"`      // ISO code (e.g., "US", "IN")
	CountryName string  `gorm:"type:text" json:"country_name"` // Full name
	City        string  `gorm:"type:text" json:"city"`
	Region      string  `gorm:"type:text" json:"region"`      // State/province name
	RegionCode  string  `gorm:"type:text" json:"region_code"` // State/province code
	Latitude    float64 `gorm:"type:float8" json:"latitude"`
	Longitude   float64 `gorm:"type:float8" json:"longitude"`
	Timezone    string  `gorm:"type:text" json:"timezone"`

	// Session Context
	FirstPageURL string `gorm:"type:text" json:"first_page_url"`
	Referrer     string `gorm:"type:text" json:"referrer"`
	UTMSource    string `gorm:"type:text" json:"utm_source"`
	UTMMedium    string `gorm:"type:text" json:"utm_medium"`
	UTMCampaign  string `gorm:"type:text" json:"utm_campaign"`

	// Timestamps
	CreatedAt      time.Time `gorm:"not null;default:now()" json:"created_at"`
	LastActivityAt time.Time `gorm:"not null;default:now();index" json:"last_activity_at"`

	// Status
	Status SessionStatus `gorm:"type:text;not null;default:'active';index" json:"status"`

	// Flexible metadata
	Metadata map[string]any `gorm:"type:jsonb;serializer:json;default:'{}'" json:"metadata,omitempty"`
}

func (Session) TableName() string {
	return "tracking_sessions"
}

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.Status == "" {
		s.Status = SessionStatusActive
	}
	return nil
}

// UpdateActivity updates the last activity timestamp
func (s *Session) UpdateActivity() {
	s.LastActivityAt = time.Now()
}

// LinkUser associates a user with this session
func (s *Session) LinkUser(userID uuid.UUID) {
	s.UserID = &userID
}
