package session

import (
	"context"
	"fflames-server/database"
	"fflames-server/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository() *Repository {
	return &Repository{
		db: database.GetDB(),
	}
}

// CreateSession creates a new session record
func (r *Repository) CreateSession(ctx context.Context, session *models.Session) error {
	return r.db.WithContext(ctx).Create(session).Error
}

// UpsertSession creates or updates a session based on session_id
func (r *Repository) UpsertSession(ctx context.Context, session *models.Session) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "session_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"last_activity_at", "user_id"}),
	}).Create(session).Error
}

// GetSessionBySessionID retrieves a session by the client-generated session ID
func (r *Repository) GetSessionBySessionID(ctx context.Context, sessionID string) (*models.Session, error) {
	var session models.Session
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// GetSessionByID retrieves a session by its UUID
func (r *Repository) GetSessionByID(ctx context.Context, id uuid.UUID) (*models.Session, error) {
	var session models.Session
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// UpdateLastActivity updates the last activity timestamp for a session
func (r *Repository) UpdateLastActivity(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("session_id = ?", sessionID).
		Update("last_activity_at", time.Now()).Error
}

// LinkUserToSession associates a user with a session
func (r *Repository) LinkUserToSession(ctx context.Context, sessionID string, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("session_id = ?", sessionID).
		Updates(map[string]any{
			"user_id":          userID,
			"last_activity_at": time.Now(),
		}).Error
}

// UpdateSessionStatus updates the status of a session
func (r *Repository) UpdateSessionStatus(ctx context.Context, sessionID string, status models.SessionStatus) error {
	return r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("session_id = ?", sessionID).
		Update("status", status).Error
}

// GetSessionsByUserID retrieves all sessions for a user
func (r *Repository) GetSessionsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Session, error) {
	var sessions []models.Session
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	return sessions, nil
}

// GetActiveSessions retrieves active sessions, optionally filtered by user
func (r *Repository) GetActiveSessions(ctx context.Context, userID *uuid.UUID, limit, offset int) ([]models.Session, error) {
	var sessions []models.Session
	query := r.db.WithContext(ctx).Where("status = ?", models.SessionStatusActive)

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	err := query.
		Order("last_activity_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&sessions).Error
	if err != nil {
		return nil, err
	}
	return sessions, nil
}

// ExpireInactiveSessions marks sessions as expired if inactive for the given duration
func (r *Repository) ExpireInactiveSessions(ctx context.Context, inactiveDuration time.Duration) (int64, error) {
	cutoff := time.Now().Add(-inactiveDuration)
	result := r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("status = ? AND last_activity_at < ?", models.SessionStatusActive, cutoff).
		Update("status", models.SessionStatusExpired)
	return result.RowsAffected, result.Error
}

// CountSessionsByDate counts sessions created on a specific date
func (r *Repository) CountSessionsByDate(ctx context.Context, date time.Time) (int64, error) {
	var count int64
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := r.db.WithContext(ctx).
		Model(&models.Session{}).
		Where("created_at >= ? AND created_at < ?", startOfDay, endOfDay).
		Count(&count).Error
	return count, err
}
