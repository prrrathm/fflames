package models

import (
	"time"

	"github.com/google/uuid"
)

type Hashtag struct {
	ID          uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Name        string    `gorm:"size:100;uniqueIndex;not null" json:"name"`
	DisplayName string    `gorm:"size:100;not null" json:"display_name"`
	VideoCount  int64     `gorm:"default:0" json:"video_count"`
	ViewCount   int64     `gorm:"default:0" json:"view_count"`
	IsBanned    bool      `gorm:"default:false" json:"is_banned"`
	CreatedAt   time.Time `json:"created_at"`
}

type VideoHashtag struct {
	VideoID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"video_id"`
	HashtagID uuid.UUID `gorm:"type:uuid;primaryKey" json:"hashtag_id"`
	Position  *int      `json:"position,omitempty"`

	// Relations
	Video   *Video   `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	Hashtag *Hashtag `gorm:"foreignKey:HashtagID" json:"hashtag,omitempty"`
}

type VideoMention struct {
	VideoID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"video_id"`
	MentionedUserID uuid.UUID `gorm:"type:uuid;primaryKey" json:"mentioned_user_id"`
	Position        *int      `json:"position,omitempty"`

	// Relations
	Video         *Video `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	MentionedUser *User  `gorm:"foreignKey:MentionedUserID" json:"mentioned_user,omitempty"`
}

func (Hashtag) TableName() string {
	return "hashtags"
}

func (VideoHashtag) TableName() string {
	return "video_hashtags"
}

func (VideoMention) TableName() string {
	return "video_mentions"
}
