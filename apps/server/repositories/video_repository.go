package repositories

import (
	"context"
	"fflames-server/database"
	"fflames-server/models"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository() *VideoRepository {
	return &VideoRepository{
		db: database.GetDB(),
	}
}

// CreateVideo creates a new video record
func (r *VideoRepository) CreateVideo(ctx context.Context, video *models.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}

// GetVideoByID retrieves a video by its ID
func (r *VideoRepository) GetVideoByID(ctx context.Context, videoID uuid.UUID) (*models.Video, error) {
	var video models.Video
	err := r.db.WithContext(ctx).Where("id = ?", videoID).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// GetVideoWithVariants retrieves a video with all its variants
func (r *VideoRepository) GetVideoWithVariants(ctx context.Context, videoID uuid.UUID) (*models.Video, error) {
	var video models.Video
	err := r.db.WithContext(ctx).
		Preload("Variants").
		Where("id = ?", videoID).
		First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

// UpdateVideo updates a video record
func (r *VideoRepository) UpdateVideo(ctx context.Context, video *models.Video) error {
	return r.db.WithContext(ctx).Save(video).Error
}

// UpdateVideoStatus updates the processing status of a video
func (r *VideoRepository) UpdateVideoStatus(ctx context.Context, videoID uuid.UUID, status string, progress int) error {
	return r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", videoID).
		Updates(map[string]interface{}{
			"status":            status,
			"encoding_progress": progress,
		}).Error
}

// CreateVariant creates a new video variant
func (r *VideoRepository) CreateVariant(ctx context.Context, variant *models.VideoVariant) error {
	return r.db.WithContext(ctx).Create(variant).Error
}

// CreateVariants creates multiple video variants
func (r *VideoRepository) CreateVariants(ctx context.Context, variants []*models.VideoVariant) error {
	return r.db.WithContext(ctx).Create(&variants).Error
}

// GetVariantsByVideoID retrieves all variants for a video
func (r *VideoRepository) GetVariantsByVideoID(ctx context.Context, videoID uuid.UUID) ([]models.VideoVariant, error) {
	var variants []models.VideoVariant
	err := r.db.WithContext(ctx).
		Where("video_id = ?", videoID).
		Order("bitrate_kbps DESC").
		Find(&variants).Error
	if err != nil {
		return nil, err
	}
	return variants, nil
}

// GetVariantByQuality retrieves a specific quality variant for a video
func (r *VideoRepository) GetVariantByQuality(ctx context.Context, videoID uuid.UUID, quality string) (*models.VideoVariant, error) {
	var variant models.VideoVariant
	err := r.db.WithContext(ctx).
		Where("video_id = ? AND quality_label = ?", videoID, quality).
		First(&variant).Error
	if err != nil {
		return nil, err
	}
	return &variant, nil
}

// GetBestVariantForBitrate finds the best quality variant that fits within the given bitrate
func (r *VideoRepository) GetBestVariantForBitrate(ctx context.Context, videoID uuid.UUID, maxBitrateKbps int) (*models.VideoVariant, error) {
	var variant models.VideoVariant
	err := r.db.WithContext(ctx).
		Where("video_id = ? AND bitrate_kbps <= ?", videoID, maxBitrateKbps).
		Order("bitrate_kbps DESC").
		First(&variant).Error
	if err != nil {
		// If no variant fits, return the lowest quality
		err = r.db.WithContext(ctx).
			Where("video_id = ?", videoID).
			Order("bitrate_kbps ASC").
			First(&variant).Error
		if err != nil {
			return nil, fmt.Errorf("no variants found for video: %w", err)
		}
	}
	return &variant, nil
}

// CreateChunk creates a new video chunk record
func (r *VideoRepository) CreateChunk(ctx context.Context, chunk *models.VideoChunk) error {
	return r.db.WithContext(ctx).Create(chunk).Error
}

// GetChunksByVariantID retrieves all chunks for a variant
func (r *VideoRepository) GetChunksByVariantID(ctx context.Context, variantID uuid.UUID) ([]models.VideoChunk, error) {
	var chunks []models.VideoChunk
	err := r.db.WithContext(ctx).
		Where("variant_id = ?", variantID).
		Order("sequence_number ASC").
		Find(&chunks).Error
	if err != nil {
		return nil, err
	}
	return chunks, nil
}

// DeleteVideo soft deletes a video
func (r *VideoRepository) DeleteVideo(ctx context.Context, videoID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Video{}, videoID).Error
}

// GetVideosByUserID retrieves all videos for a user
func (r *VideoRepository) GetVideosByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Video, error) {
	var videos []models.Video
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error
	if err != nil {
		return nil, err
	}
	return videos, nil
}
