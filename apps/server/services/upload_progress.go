package services

import (
	"context"
	"encoding/json"
	"fflames-server/services/redis"
	"fmt"
	"sync"
	"time"

	goredis "github.com/go-redis/redis/v8"
)

// UploadProgress represents the current state of a video upload/processing
type UploadProgress struct {
	UploadID       string `json:"upload_id"`
	Stage          string `json:"stage"`    // "uploading", "compressing", "encoding", "uploading_chunks", "completed", "failed"
	Progress       int    `json:"progress"` // 0-100
	Message        string `json:"message"`
	CurrentQuality string `json:"current_quality,omitempty"` // e.g., "720p"
	BytesProcessed int64  `json:"bytes_processed,omitempty"`
	TotalBytes     int64  `json:"total_bytes,omitempty"`
	UpdatedAt      int64  `json:"updated_at"` // Unix timestamp
}

type UploadProgressService struct {
	redisClient *goredis.Client
	subscribers map[string][]chan *UploadProgress
	mu          sync.RWMutex
}

var (
	uploadProgressServiceInstance *UploadProgressService
	uploadProgressOnce            sync.Once
)

// GetUploadProgressService returns a singleton instance of UploadProgressService
func GetUploadProgressService() *UploadProgressService {
	uploadProgressOnce.Do(func() {
		uploadProgressServiceInstance = &UploadProgressService{
			redisClient: redis.GetClient(),
			subscribers: make(map[string][]chan *UploadProgress),
		}
	})
	return uploadProgressServiceInstance
}

// UpdateProgress updates the progress for a given upload ID
func (s *UploadProgressService) UpdateProgress(ctx context.Context, progress *UploadProgress) error {
	progress.UpdatedAt = time.Now().Unix()

	// Store in Redis with 1 hour TTL
	key := fmt.Sprintf("upload_progress:%s", progress.UploadID)
	data, err := json.Marshal(progress)
	if err != nil {
		return fmt.Errorf("failed to marshal progress: %w", err)
	}

	if err := s.redisClient.Set(ctx, key, data, 1*time.Hour).Err(); err != nil {
		return fmt.Errorf("failed to store progress in Redis: %w", err)
	}

	// Notify subscribers
	s.notifySubscribers(progress)

	return nil
}

// GetProgress retrieves the current progress for an upload ID
func (s *UploadProgressService) GetProgress(ctx context.Context, uploadID string) (*UploadProgress, error) {
	key := fmt.Sprintf("upload_progress:%s", uploadID)

	data, err := s.redisClient.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("progress not found: %w", err)
	}

	var progress UploadProgress
	if err := json.Unmarshal(data, &progress); err != nil {
		return nil, fmt.Errorf("failed to unmarshal progress: %w", err)
	}

	return &progress, nil
}

// Subscribe creates a new subscription channel for an upload ID
func (s *UploadProgressService) Subscribe(uploadID string) chan *UploadProgress {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *UploadProgress, 10)
	s.subscribers[uploadID] = append(s.subscribers[uploadID], ch)

	return ch
}

// Unsubscribe removes a subscription channel
func (s *UploadProgressService) Unsubscribe(uploadID string, ch chan *UploadProgress) {
	s.mu.Lock()
	defer s.mu.Unlock()

	subscribers := s.subscribers[uploadID]
	for i, sub := range subscribers {
		if sub == ch {
			// Remove this subscriber
			s.subscribers[uploadID] = append(subscribers[:i], subscribers[i+1:]...)
			close(ch)
			break
		}
	}

	// Clean up if no more subscribers
	if len(s.subscribers[uploadID]) == 0 {
		delete(s.subscribers, uploadID)
	}
}

// notifySubscribers sends progress updates to all subscribers
func (s *UploadProgressService) notifySubscribers(progress *UploadProgress) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	subscribers := s.subscribers[progress.UploadID]
	for _, ch := range subscribers {
		select {
		case ch <- progress:
		default:
			// Channel is full, skip this update
		}
	}
}

// DeleteProgress removes progress data from Redis
func (s *UploadProgressService) DeleteProgress(ctx context.Context, uploadID string) error {
	key := fmt.Sprintf("upload_progress:%s", uploadID)
	return s.redisClient.Del(ctx, key).Err()
}

// Helper functions to create common progress updates

func NewUploadProgress(uploadID string) *UploadProgress {
	return &UploadProgress{
		UploadID:  uploadID,
		Stage:     "uploading",
		Progress:  0,
		Message:   "Starting upload...",
		UpdatedAt: time.Now().Unix(),
	}
}

func UploadingProgress(uploadID string, bytesProcessed, totalBytes int64) *UploadProgress {
	progress := int(float64(bytesProcessed) / float64(totalBytes) * 100)
	if progress > 100 {
		progress = 100
	}

	return &UploadProgress{
		UploadID:       uploadID,
		Stage:          "uploading",
		Progress:       progress,
		Message:        fmt.Sprintf("Uploading... %d%%", progress),
		BytesProcessed: bytesProcessed,
		TotalBytes:     totalBytes,
		UpdatedAt:      time.Now().Unix(),
	}
}

func CompressingProgress(uploadID string, progress int) *UploadProgress {
	return &UploadProgress{
		UploadID:  uploadID,
		Stage:     "compressing",
		Progress:  progress,
		Message:   fmt.Sprintf("Compressing video... %d%%", progress),
		UpdatedAt: time.Now().Unix(),
	}
}

func EncodingProgress(uploadID string, quality string, progress int) *UploadProgress {
	return &UploadProgress{
		UploadID:       uploadID,
		Stage:          "encoding",
		Progress:       progress,
		Message:        fmt.Sprintf("Encoding %s quality... %d%%", quality, progress),
		CurrentQuality: quality,
		UpdatedAt:      time.Now().Unix(),
	}
}

func UploadingChunksProgress(uploadID string, quality string, progress int) *UploadProgress {
	return &UploadProgress{
		UploadID:       uploadID,
		Stage:          "uploading_chunks",
		Progress:       progress,
		Message:        fmt.Sprintf("Uploading %s chunks... %d%%", quality, progress),
		CurrentQuality: quality,
		UpdatedAt:      time.Now().Unix(),
	}
}

func CompletedProgress(uploadID string) *UploadProgress {
	return &UploadProgress{
		UploadID:  uploadID,
		Stage:     "completed",
		Progress:  100,
		Message:   "Video processing completed!",
		UpdatedAt: time.Now().Unix(),
	}
}

func FailedProgress(uploadID string, errorMsg string) *UploadProgress {
	return &UploadProgress{
		UploadID:  uploadID,
		Stage:     "failed",
		Progress:  0,
		Message:   fmt.Sprintf("Failed: %s", errorMsg),
		UpdatedAt: time.Now().Unix(),
	}
}
