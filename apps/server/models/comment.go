package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Comment struct {
	ID            uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	VideoID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"video_id"`
	UserID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	ParentID      *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	ReplyToUserID *uuid.UUID     `gorm:"type:uuid" json:"reply_to_user_id,omitempty"`
	Content       string         `gorm:"size:1000;not null" json:"content"`
	LikeCount     int64          `gorm:"default:0" json:"like_count"`
	ReplyCount    int64          `gorm:"default:0" json:"reply_count"`
	Status        string         `gorm:"size:20;default:'visible'" json:"status"`
	IsPinned      bool           `gorm:"default:false" json:"is_pinned"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Video       *Video    `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User        *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Parent      *Comment  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	ReplyToUser *User     `gorm:"foreignKey:ReplyToUserID" json:"reply_to_user,omitempty"`
	Replies     []Comment `gorm:"foreignKey:ParentID" json:"replies,omitempty"`
}

type CommentLike struct {
	CommentID uuid.UUID `gorm:"type:uuid;primaryKey" json:"comment_id"`
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`

	// Relations
	Comment *Comment `gorm:"foreignKey:CommentID" json:"comment,omitempty"`
	User    *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type CommentMention struct {
	CommentID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"comment_id"`
	MentionedUserID uuid.UUID `gorm:"type:uuid;primaryKey" json:"mentioned_user_id"`

	// Relations
	Comment       *Comment `gorm:"foreignKey:CommentID" json:"comment,omitempty"`
	MentionedUser *User    `gorm:"foreignKey:MentionedUserID" json:"mentioned_user,omitempty"`
}

func (Comment) TableName() string {
	return "comments"
}

func (CommentLike) TableName() string {
	return "comment_likes"
}

func (CommentMention) TableName() string {
	return "comment_mentions"
}
