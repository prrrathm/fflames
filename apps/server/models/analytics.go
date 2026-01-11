package models

import (
	"time"

	"github.com/google/uuid"
)

type EngagementEvent struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	EventType  string    `gorm:"size:30;not null;index" json:"event_type"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	TargetType string    `gorm:"size:20;not null" json:"target_type"`
	TargetID   uuid.UUID `gorm:"type:uuid;not null;index" json:"target_id"`
	Metadata   *string   `gorm:"type:jsonb" json:"metadata,omitempty"`
	SessionID  *string   `gorm:"size:64" json:"session_id,omitempty"`
	DeviceType *string   `gorm:"size:20" json:"device_type,omitempty"`
	CreatedAt  time.Time `json:"created_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type SearchHistory struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Query       string    `gorm:"size:255;not null" json:"query"`
	ResultCount *int      `json:"result_count,omitempty"`
	CreatedAt   time.Time `json:"created_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Report struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	ReporterID  *uuid.UUID `gorm:"type:uuid;index" json:"reporter_id,omitempty"`
	TargetType  string     `gorm:"size:20;not null" json:"target_type"`
	TargetID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"target_id"`
	Reason      string     `gorm:"size:50;not null" json:"reason"`
	Description *string    `gorm:"size:500" json:"description,omitempty"`
	Status      string     `gorm:"size:20;default:'pending';index" json:"status"` // 'pending', 'reviewed', 'actioned', 'dismissed'
	ReviewedBy  *uuid.UUID `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt  *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`

	// Relations
	Reporter *User `gorm:"foreignKey:ReporterID" json:"reporter,omitempty"`
	Reviewer *User `gorm:"foreignKey:ReviewedBy" json:"reviewer,omitempty"`
}

func (EngagementEvent) TableName() string {
	return "engagement_events"
}

func (SearchHistory) TableName() string {
	return "search_history"
}

func (Report) TableName() string {
	return "reports"
}
