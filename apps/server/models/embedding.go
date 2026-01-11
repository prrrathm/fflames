package models

import (
	"time"

	"github.com/google/uuid"
)

// VideoEmbedding stores vector embeddings for videos
// Note: vector fields are stored as strings in GORM, actual vector operations happen in PostgreSQL
type VideoEmbedding struct {
	VideoID           uuid.UUID `gorm:"type:uuid;primary_key" json:"video_id"`
	VisualEmbedding   *string   `gorm:"type:vector(512)" json:"visual_embedding,omitempty"`   // pgvector
	AudioEmbedding    *string   `gorm:"type:vector(256)" json:"audio_embedding,omitempty"`    // pgvector
	TextEmbedding     *string   `gorm:"type:vector(384)" json:"text_embedding,omitempty"`     // pgvector
	CombinedEmbedding *string   `gorm:"type:vector(384)" json:"combined_embedding,omitempty"` // pgvector
	ModelVersion      *string   `gorm:"size:20" json:"model_version,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"-"`
}

// UserEmbedding stores vector embeddings for user preferences
type UserEmbedding struct {
	UserID                uuid.UUID `gorm:"type:uuid;primary_key" json:"user_id"`
	PreferenceEmbedding   *string   `gorm:"type:vector(384)" json:"preference_embedding,omitempty"`    // pgvector
	ContentStyleEmbedding *string   `gorm:"type:vector(384)" json:"content_style_embedding,omitempty"` // pgvector
	ModelVersion          *string   `gorm:"size:20" json:"model_version,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"-"`
}

func (VideoEmbedding) TableName() string {
	return "video_embeddings"
}

func (UserEmbedding) TableName() string {
	return "user_embeddings"
}
