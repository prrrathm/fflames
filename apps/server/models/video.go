package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Video struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID  uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Caption *string   `gorm:"size:2200" json:"caption,omitempty"`

	// Streaming manifests (stored in bucket)
	DashManifestURL *string `gorm:"type:text" json:"dash_manifest_url,omitempty"`
	HlsManifestURL  *string `gorm:"type:text" json:"hls_manifest_url,omitempty"`

	// Original upload info
	OriginalFileURL       *string `gorm:"type:text" json:"original_file_url,omitempty"`
	ThumbnailURL          *string `gorm:"type:text" json:"thumbnail_url,omitempty"`
	DurationMs            int     `gorm:"not null" json:"duration_ms"`
	Width                 *int    `json:"width,omitempty"`
	Height                *int    `json:"height,omitempty"`
	OriginalFileSizeBytes *int64  `json:"original_file_size_bytes,omitempty"`

	// Processing status
	Status           string  `gorm:"size:20;default:'processing'" json:"status"`
	EncodingProgress int     `gorm:"default:0" json:"encoding_progress"`
	EncodingJobID    *string `gorm:"size:255" json:"encoding_job_id,omitempty"`

	// Settings
	Visibility    string `gorm:"size:20;default:'public'" json:"visibility"`
	AllowComments bool   `gorm:"default:true" json:"allow_comments"`
	AllowDuets    bool   `gorm:"default:true" json:"allow_duets"`
	AllowStitches bool   `gorm:"default:true" json:"allow_stitches"`
	IsAd          bool   `gorm:"default:false" json:"is_ad"`

	// Relations
	OriginalVideoID  *uuid.UUID `gorm:"type:uuid" json:"original_video_id,omitempty"`
	SoundID          *uuid.UUID `gorm:"type:uuid" json:"sound_id,omitempty"`
	SoundStartTimeMs int        `gorm:"default:0" json:"sound_start_time_ms"`

	PublishedAt *time.Time     `json:"published_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Lazy loaded relations
	User     *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Sound    *Sound         `gorm:"foreignKey:SoundID" json:"sound,omitempty"`
	Stats    *VideoStats    `gorm:"foreignKey:VideoID" json:"stats,omitempty"`
	Features *VideoFeatures `gorm:"foreignKey:VideoID" json:"features,omitempty"`
	Variants []VideoVariant `gorm:"foreignKey:VideoID" json:"variants,omitempty"`
	Chunks   []VideoChunk   `gorm:"foreignKey:VideoID" json:"chunks,omitempty"`
}

type VideoStats struct {
	VideoID         uuid.UUID `gorm:"type:uuid;primary_key" json:"video_id"`
	ViewCount       int64     `gorm:"default:0" json:"view_count"`
	LikeCount       int64     `gorm:"default:0" json:"like_count"`
	CommentCount    int64     `gorm:"default:0" json:"comment_count"`
	ShareCount      int64     `gorm:"default:0" json:"share_count"`
	SaveCount       int64     `gorm:"default:0" json:"save_count"`
	DuetCount       int64     `gorm:"default:0" json:"duet_count"`
	AvgWatchPercent float32   `gorm:"default:0" json:"avg_watch_percent"`
	UpdatedAt       time.Time `json:"updated_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"-"`
}

type VideoFeatures struct {
	VideoID        uuid.UUID `gorm:"type:uuid;primary_key" json:"video_id"`
	EngagementRate float32   `gorm:"default:0" json:"engagement_rate"`
	CompletionRate float32   `gorm:"default:0" json:"completion_rate"`
	LikeRate       float32   `gorm:"default:0" json:"like_rate"`
	CommentRate    float32   `gorm:"default:0" json:"comment_rate"`
	ShareRate      float32   `gorm:"default:0" json:"share_rate"`
	ViralityScore  float32   `gorm:"default:0" json:"virality_score"`
	QualityScore   float32   `gorm:"default:0" json:"quality_score"`
	TrendingScore  float32   `gorm:"default:0" json:"trending_score"`
	ComputedAt     time.Time `json:"computed_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"-"`
}

type VideoVariant struct {
	ID      uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	VideoID uuid.UUID `gorm:"type:uuid;not null;index" json:"video_id"`

	// Quality specifications
	QualityLabel string `gorm:"size:20;not null" json:"quality_label"` // '360p', '480p', '720p', '1080p', '1440p', '4k'
	Width        int    `gorm:"not null" json:"width"`
	Height       int    `gorm:"not null" json:"height"`
	BitrateKbps  int    `gorm:"not null" json:"bitrate_kbps"`
	Framerate    *int   `json:"framerate,omitempty"`

	// Codec info
	VideoCodec string  `gorm:"size:20;not null" json:"video_codec"`  // 'h264', 'h265', 'vp9', 'av1'
	AudioCodec *string `gorm:"size:20" json:"audio_codec,omitempty"` // 'aac', 'opus', 'mp3'

	// Storage
	PlaylistURL       string `gorm:"type:text;not null" json:"playlist_url"` // M3U8 or segment list URL in bucket
	TotalSizeBytes    int64  `gorm:"default:0" json:"total_size_bytes"`
	SegmentDurationMs int    `gorm:"default:4000" json:"segment_duration_ms"` // Typical: 2-10 seconds
	TotalSegments     int    `gorm:"default:0" json:"total_segments"`

	// Status
	Status              string     `gorm:"size:20;default:'encoding'" json:"status"`
	EncodingCompletedAt *time.Time `json:"encoding_completed_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Video  *Video       `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	Chunks []VideoChunk `gorm:"foreignKey:VariantID" json:"chunks,omitempty"`
}

type VideoChunk struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	VariantID uuid.UUID `gorm:"type:uuid;not null;index" json:"variant_id"`
	VideoID   uuid.UUID `gorm:"type:uuid;not null;index" json:"video_id"` // Denormalized for faster queries

	// Chunk identification
	SequenceNumber int `gorm:"not null" json:"sequence_number"` // 0, 1, 2, 3... for playback order
	StartTimeMs    int `gorm:"not null" json:"start_time_ms"`
	EndTimeMs      int `gorm:"not null" json:"end_time_ms"`
	// DurationMs is calculated: end_time_ms - start_time_ms

	// Storage
	BucketKey  string  `gorm:"type:text;not null" json:"bucket_key"` // S3/GCS/Minio key: videos/{video_id}/{quality}/{sequence}.m4s
	BucketName string  `gorm:"size:100;not null" json:"bucket_name"`
	CdnURL     *string `gorm:"type:text" json:"cdn_url,omitempty"` // CDN URL for direct access

	// Metadata
	SizeBytes  int64   `gorm:"not null" json:"size_bytes"`
	Checksum   *string `gorm:"size:64" json:"checksum,omitempty"` // MD5 or SHA256 for integrity
	IsKeyframe bool    `gorm:"default:false" json:"is_keyframe"`  // True if starts with I-frame (seekable)

	// Status
	Status     string     `gorm:"size:20;default:'processing'" json:"status"`
	UploadedAt *time.Time `json:"uploaded_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relations
	Variant *VideoVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	Video   *Video        `gorm:"foreignKey:VideoID" json:"video,omitempty"`
}

type ChunkDeliveryEvent struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ChunkID   *uuid.UUID `gorm:"type:uuid;index" json:"chunk_id,omitempty"`
	VideoID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"video_id"` // Denormalized
	VariantID uuid.UUID  `gorm:"type:uuid;not null" json:"variant_id"`     // Denormalized

	// Request info
	UserID         *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	SessionID      *string    `gorm:"size:64;index" json:"session_id,omitempty"`
	SequenceNumber int        `gorm:"not null" json:"sequence_number"`

	// Delivery info
	KafkaTopic     *string `gorm:"size:100" json:"kafka_topic,omitempty"`
	KafkaPartition *int    `json:"kafka_partition,omitempty"`
	KafkaOffset    *int64  `json:"kafka_offset,omitempty"`
	DeliveryStatus *string `gorm:"size:20" json:"delivery_status,omitempty"` // 'queued', 'sent', 'acknowledged', 'failed'

	// Network info
	BytesSent      *int64  `json:"bytes_sent,omitempty"`
	ClientIP       *string `gorm:"type:inet" json:"client_ip,omitempty"`
	CdnCacheStatus *string `gorm:"size:20" json:"cdn_cache_status,omitempty"` // 'HIT', 'MISS', 'BYPASS'

	// Timing
	RequestTimeMs *int      `json:"request_time_ms,omitempty"` // Time to process request
	CreatedAt     time.Time `json:"created_at"`

	// Relations
	Chunk *VideoChunk `gorm:"foreignKey:ChunkID" json:"chunk,omitempty"`
	User  *User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type VideoView struct {
	ID              int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	VideoID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"video_id"`
	UserID          *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	SessionID       *string    `gorm:"size:64" json:"session_id,omitempty"`
	WatchDurationMs int        `gorm:"not null" json:"watch_duration_ms"`
	TotalDurationMs int        `gorm:"not null" json:"total_duration_ms"`
	// WatchPercent is calculated: watch_duration_ms / total_duration_ms
	Looped     bool      `gorm:"default:false" json:"looped"`
	Source     *string   `gorm:"size:30" json:"source,omitempty"`
	DeviceType *string   `gorm:"size:20" json:"device_type,omitempty"`
	CreatedAt  time.Time `json:"created_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User  *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type VideoLike struct {
	VideoID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"video_id"`
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CreatedAt time.Time `json:"created_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User  *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type VideoSave struct {
	VideoID      uuid.UUID  `gorm:"type:uuid;primaryKey" json:"video_id"`
	UserID       uuid.UUID  `gorm:"type:uuid;primaryKey" json:"user_id"`
	CollectionID *uuid.UUID `gorm:"type:uuid" json:"collection_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`

	// Relations
	Video      *Video      `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User       *User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Collection *Collection `gorm:"foreignKey:CollectionID" json:"collection,omitempty"`
}

type VideoShare struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	VideoID   uuid.UUID  `gorm:"type:uuid;not null;index" json:"video_id"`
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	ShareType string     `gorm:"size:20;not null" json:"share_type"`
	CreatedAt time.Time  `json:"created_at"`

	// Relations
	Video *Video `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User  *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Collection struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Name       string    `gorm:"size:100;not null" json:"name"`
	IsPrivate  bool      `gorm:"default:true" json:"is_private"`
	VideoCount int64     `gorm:"default:0" json:"video_count"`
	CreatedAt  time.Time `json:"created_at"`

	// Relations
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Video) TableName() string {
	return "videos"
}

func (VideoStats) TableName() string {
	return "video_stats"
}

func (VideoFeatures) TableName() string {
	return "video_features"
}

func (VideoVariant) TableName() string {
	return "video_variants"
}

func (VideoChunk) TableName() string {
	return "video_chunks"
}

func (ChunkDeliveryEvent) TableName() string {
	return "chunk_delivery_events"
}

func (VideoView) TableName() string {
	return "video_views"
}

func (VideoLike) TableName() string {
	return "video_likes"
}

func (VideoSave) TableName() string {
	return "video_saves"
}

func (VideoShare) TableName() string {
	return "video_shares"
}

func (Collection) TableName() string {
	return "collections"
}
