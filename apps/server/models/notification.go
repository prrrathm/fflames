package models

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID             uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Type           string     `gorm:"size:30;not null" json:"type"`
	ActorID        *uuid.UUID `gorm:"type:uuid" json:"actor_id,omitempty"`
	TargetType     *string    `gorm:"size:20" json:"target_type,omitempty"`
	TargetID       *uuid.UUID `gorm:"type:uuid" json:"target_id,omitempty"`
	ContentPreview *string    `gorm:"size:200" json:"content_preview,omitempty"`
	IsRead         bool       `gorm:"default:false" json:"is_read"`
	CreatedAt      time.Time  `json:"created_at"`

	// Relations
	User  *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Actor *User `gorm:"foreignKey:ActorID" json:"actor,omitempty"`
}

func (Notification) TableName() string {
	return "notifications"
}
