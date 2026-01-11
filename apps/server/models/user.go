package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Username     string         `gorm:"uniqueIndex;size:30;not null" json:"username"`
	Email        string         `gorm:"uniqueIndex;size:255;not null" json:"email"`
	Phone        *string        `gorm:"uniqueIndex;size:20" json:"phone,omitempty"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Status       string         `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Profile  *UserProfile  `gorm:"foreignKey:UserID" json:"profile,omitempty"`
	Stats    *UserStats    `gorm:"foreignKey:UserID" json:"stats,omitempty"`
	Videos   []Video       `gorm:"foreignKey:UserID" json:"videos,omitempty"`
	Features *UserFeatures `gorm:"foreignKey:UserID" json:"features,omitempty"`
}

type UserProfile struct {
	UserID        uuid.UUID  `gorm:"type:uuid;primary_key" json:"user_id"`
	DisplayName   *string    `gorm:"size:50" json:"display_name,omitempty"`
	Bio           *string    `gorm:"size:500" json:"bio,omitempty"`
	AvatarURL     *string    `gorm:"type:text" json:"avatar_url,omitempty"`
	CoverURL      *string    `gorm:"type:text" json:"cover_url,omitempty"`
	Website       *string    `gorm:"size:255" json:"website,omitempty"`
	Location      *string    `gorm:"size:100" json:"location,omitempty"`
	DateOfBirth   *time.Time `gorm:"type:date" json:"date_of_birth,omitempty"`
	IsVerified    bool       `gorm:"default:false" json:"is_verified"`
	IsPrivate     bool       `gorm:"default:false" json:"is_private"`
	AllowComments string     `gorm:"size:20;default:'everyone'" json:"allow_comments"`
	AllowDuets    string     `gorm:"size:20;default:'everyone'" json:"allow_duets"`
	AllowStitches string     `gorm:"size:20;default:'everyone'" json:"allow_stitches"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	// Relations
	User User `gorm:"foreignKey:UserID;references:ID" json:"-"`
}

type UserStats struct {
	UserID         uuid.UUID `gorm:"type:uuid;primary_key" json:"user_id"`
	FollowerCount  int64     `gorm:"default:0" json:"follower_count"`
	FollowingCount int64     `gorm:"default:0" json:"following_count"`
	VideoCount     int64     `gorm:"default:0" json:"video_count"`
	TotalLikes     int64     `gorm:"default:0" json:"total_likes"`
	UpdatedAt      time.Time `json:"updated_at"`

	// Relations
	User User `gorm:"foreignKey:UserID;references:ID" json:"-"`
}

type UserFollow struct {
	FollowerID  uuid.UUID `gorm:"type:uuid;primaryKey" json:"follower_id"`
	FollowingID uuid.UUID `gorm:"type:uuid;primaryKey" json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`

	// Relations
	Follower  User `gorm:"foreignKey:FollowerID;references:ID" json:"follower,omitempty"`
	Following User `gorm:"foreignKey:FollowingID;references:ID" json:"following,omitempty"`
}

type UserBlock struct {
	BlockerID uuid.UUID `gorm:"type:uuid;primaryKey" json:"blocker_id"`
	BlockedID uuid.UUID `gorm:"type:uuid;primaryKey" json:"blocked_id"`
	CreatedAt time.Time `json:"created_at"`

	// Relations
	Blocker User `gorm:"foreignKey:BlockerID;references:ID" json:"blocker,omitempty"`
	Blocked User `gorm:"foreignKey:BlockedID;references:ID" json:"blocked,omitempty"`
}

type UserFeatures struct {
	UserID              uuid.UUID `gorm:"type:uuid;primary_key" json:"user_id"`
	AvgWatchPercent7d   float32   `gorm:"default:0" json:"avg_watch_percent_7d"`
	AvgWatchPercent30d  float32   `gorm:"default:0" json:"avg_watch_percent_30d"`
	LikeRate7d          float32   `gorm:"default:0" json:"like_rate_7d"`
	CommentRate7d       float32   `gorm:"default:0" json:"comment_rate_7d"`
	ShareRate7d         float32   `gorm:"default:0" json:"share_rate_7d"`
	PreferredCategories string    `gorm:"type:jsonb;default:'{}'" json:"preferred_categories"`
	PreferredDurations  string    `gorm:"type:jsonb;default:'{}'" json:"preferred_durations"`
	ActiveHours         string    `gorm:"type:jsonb;default:'{}'" json:"active_hours"`
	SessionFrequency    float32   `gorm:"default:0" json:"session_frequency"`
	AvgSessionLengthMs  int64     `gorm:"default:0" json:"avg_session_length_ms"`
	ComputedAt          time.Time `json:"computed_at"`

	// Relations
	User User `gorm:"foreignKey:UserID;references:ID" json:"-"`
}

func (User) TableName() string {
	return "users"
}

func (UserProfile) TableName() string {
	return "user_profiles"
}

func (UserStats) TableName() string {
	return "user_stats"
}

func (UserFollow) TableName() string {
	return "user_follows"
}

func (UserBlock) TableName() string {
	return "user_blocks"
}

func (UserFeatures) TableName() string {
	return "user_features"
}
