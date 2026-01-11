package models

import (
	"time"

	"github.com/google/uuid"
)

type Sound struct {
	ID              uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Title           string     `gorm:"size:255;not null" json:"title"`
	Artist          *string    `gorm:"size:255" json:"artist,omitempty"`
	AudioURL        string     `gorm:"type:text;not null" json:"audio_url"`
	DurationMs      int        `gorm:"not null" json:"duration_ms"`
	CoverImageURL   *string    `gorm:"type:text" json:"cover_image_url,omitempty"`
	OriginalVideoID *uuid.UUID `gorm:"type:uuid" json:"original_video_id,omitempty"`
	IsOriginal      bool       `gorm:"default:false" json:"is_original"`
	UsageCount      int64      `gorm:"default:0" json:"usage_count"`
	IsBanned        bool       `gorm:"default:false" json:"is_banned"`
	CreatedAt       time.Time  `json:"created_at"`

	// Relations
	OriginalVideo *Video `gorm:"foreignKey:OriginalVideoID" json:"original_video,omitempty"`
}

type SoundEmbedding struct {
	SoundID        uuid.UUID `gorm:"type:uuid;primary_key" json:"sound_id"`
	AudioEmbedding *string   `gorm:"type:vector(256)" json:"audio_embedding,omitempty"` // pgvector
	ModelVersion   *string   `gorm:"size:20" json:"model_version,omitempty"`
	CreatedAt      time.Time `json:"created_at"`

	// Relations
	Sound *Sound `gorm:"foreignKey:SoundID" json:"-"`
}

func (Sound) TableName() string {
	return "sounds"
}

func (SoundEmbedding) TableName() string {
	return "sound_embeddings"
}
