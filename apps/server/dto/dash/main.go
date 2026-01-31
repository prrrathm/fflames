package dash

import (
	"context"
	"mime/multipart"

	"github.com/google/uuid"
)

type contextKey string

const (
	serveVideoKey     contextKey = "serveVideoData"
	uploadVideoKey    contextKey = "uploadVideoData"
	uploadProgressKey contextKey = "uploadProgressData"
)

type ServeVideoData struct {
	VideoID uuid.UUID
	Quality string
}

type UploadVideoData struct {
	File     multipart.File
	Header   *multipart.FileHeader
	Compress bool
	Caption  string
}

type UploadProgressData struct {
	UploadID string
}

type ServeVideoResponse struct {
	VideoID            uuid.UUID `json:"video_id"`
	Quality            string    `json:"quality"`
	Width              int       `json:"width"`
	Height             int       `json:"height"`
	BitrateKbps        int       `json:"bitrate_kbps"`
	VideoCodec         string    `json:"video_codec"`
	AudioCodec         *string   `json:"audio_codec,omitempty"`
	ManifestURL        string    `json:"manifest_url"`
	SegmentDurationMs  int       `json:"segment_duration_ms"`
	TotalSegments      int       `json:"total_segments"`
	DurationMs         int       `json:"duration_ms"`
	AvailableQualities []string  `json:"available_qualities"`
}

type ServeVideoProcessingResponse struct {
	Status           string `json:"status"`
	EncodingProgress int    `json:"progress"`
	Message          string `json:"message"`
}

type UploadVideoResponse struct {
	UploadID string `json:"upload_id"`
	VideoID  string `json:"video_id"`
	Message  string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// SetServeVideoData stores validated ServeVideo data in the context.
func SetServeVideoData(ctx context.Context, data *ServeVideoData) context.Context {
	return context.WithValue(ctx, serveVideoKey, data)
}

// GetServeVideoData retrieves validated ServeVideo data from the request context.
func GetServeVideoData(ctx context.Context) *ServeVideoData {
	data, _ := ctx.Value(serveVideoKey).(*ServeVideoData)
	return data
}

// SetUploadVideoData stores validated UploadVideo data in the context.
func SetUploadVideoData(ctx context.Context, data *UploadVideoData) context.Context {
	return context.WithValue(ctx, uploadVideoKey, data)
}

// GetUploadVideoData retrieves validated UploadVideo data from the request context.
func GetUploadVideoData(ctx context.Context) *UploadVideoData {
	data, _ := ctx.Value(uploadVideoKey).(*UploadVideoData)
	return data
}

// SetUploadProgressData stores validated UploadProgress data in the context.
func SetUploadProgressData(ctx context.Context, data *UploadProgressData) context.Context {
	return context.WithValue(ctx, uploadProgressKey, data)
}

// GetUploadProgressData retrieves validated UploadProgress data from the request context.
func GetUploadProgressData(ctx context.Context) *UploadProgressData {
	data, _ := ctx.Value(uploadProgressKey).(*UploadProgressData)
	return data
}
