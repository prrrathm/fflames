package event

import (
	"context"
	"fflames-server/database"
	"fflames-server/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository() *Repository {
	return &Repository{
		db: database.GetDB(),
	}
}

// CreateEvent creates a new event record
func (r *Repository) CreateEvent(ctx context.Context, event *models.Event) error {
	return r.db.WithContext(ctx).Create(event).Error
}

// CreateEvents creates multiple event records in a batch
func (r *Repository) CreateEvents(ctx context.Context, events []*models.Event) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&events).Error
}

// GetEventByID retrieves an event by its ID
func (r *Repository) GetEventByID(ctx context.Context, eventID uuid.UUID) (*models.Event, error) {
	var event models.Event
	err := r.db.WithContext(ctx).Where("id = ?", eventID).First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// GetEventsBySessionID retrieves all events for a session
func (r *Repository) GetEventsBySessionID(ctx context.Context, sessionID string, limit, offset int) ([]models.Event, error) {
	var events []models.Event
	err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetEventsByUserID retrieves all events for a user
func (r *Repository) GetEventsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Event, error) {
	var events []models.Event
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetEventsByName retrieves events by event name
func (r *Repository) GetEventsByName(ctx context.Context, eventName string, limit, offset int) ([]models.Event, error) {
	var events []models.Event
	err := r.db.WithContext(ctx).
		Where("event_name = ?", eventName).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetEventsByCategory retrieves events by category
func (r *Repository) GetEventsByCategory(ctx context.Context, category models.EventCategory, limit, offset int) ([]models.Event, error) {
	var events []models.Event
	err := r.db.WithContext(ctx).
		Where("event_category = ?", category).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetEventsByDateRange retrieves events within a date range
func (r *Repository) GetEventsByDateRange(ctx context.Context, start, end time.Time, limit, offset int) ([]models.Event, error) {
	var events []models.Event
	err := r.db.WithContext(ctx).
		Where("created_at >= ? AND created_at <= ?", start, end).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

// CountEventsByName counts events by name within a date range
func (r *Repository) CountEventsByName(ctx context.Context, eventName string, start, end time.Time) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.Event{}).Where("event_name = ?", eventName)

	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Count(&count).Error
	return count, err
}

// CountEventsByCategory counts events by category within a date range
func (r *Repository) CountEventsByCategory(ctx context.Context, category models.EventCategory, start, end time.Time) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.Event{}).Where("event_category = ?", category)

	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Count(&count).Error
	return count, err
}

// GetPageViewsByURL counts page views for a specific URL
func (r *Repository) GetPageViewsByURL(ctx context.Context, pageURL string, start, end time.Time) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&models.Event{}).
		Where("event_name = ? AND page_url = ?", models.EventNamePageView, pageURL)

	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Count(&count).Error
	return count, err
}

// GetUniqueSessionsCount counts unique sessions within a date range
func (r *Repository) GetUniqueSessionsCount(ctx context.Context, start, end time.Time) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).
		Model(&models.Event{}).
		Select("COUNT(DISTINCT session_id)")

	if !start.IsZero() {
		query = query.Where("created_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("created_at <= ?", end)
	}

	err := query.Scan(&count).Error
	return count, err
}

// DeleteOldEvents deletes events older than the specified duration
func (r *Repository) DeleteOldEvents(ctx context.Context, olderThan time.Duration) (int64, error) {
	cutoff := time.Now().Add(-olderThan)
	result := r.db.WithContext(ctx).
		Where("created_at < ?", cutoff).
		Delete(&models.Event{})
	return result.RowsAffected, result.Error
}
