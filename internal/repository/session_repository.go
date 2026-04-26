package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/raaf17/planta-track-backend/internal/entity"
	"gorm.io/gorm"
)

type SessionRepository interface {
	Create(ctx context.Context, s *entity.Session) error
	FindByRefreshToken(ctx context.Context, token string) (*entity.Session, error)
	FindByID(ctx context.Context, id string) (*entity.Session, error)
	FindByUserID(ctx context.Context, userID string) ([]entity.Session, error)
	FindActiveFCMTokens(ctx context.Context, userIDs []string) ([]string, error)
	UpdateFCMToken(ctx context.Context, sessionID, fcmToken string) error
	Revoke(ctx context.Context, id string) error
	RevokeAllByUserID(ctx context.Context, userID string) error
	SetAccessToken(ctx context.Context, userID, sessionID, token string, ttl time.Duration) error
	GetAccessToken(ctx context.Context, token string) (userID, sessionID string, err error)
	DeleteAccessToken(ctx context.Context, token string) error
}

type sessionRepositoryImpl struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewSessionRepository(db *gorm.DB, rdb *redis.Client) SessionRepository {
	return &sessionRepositoryImpl{DB: db, Redis: rdb}
}

func (r *sessionRepositoryImpl) Create(ctx context.Context, s *entity.Session) error {
	return withContext(r.DB, ctx).Create(s).Error
}

func (r *sessionRepositoryImpl) FindByRefreshToken(ctx context.Context, token string) (*entity.Session, error) {
	s := new(entity.Session)
	err := withContext(r.DB, ctx).
		Where("refresh_token = ? AND is_active = TRUE AND expires_at > NOW()", token).
		First(s).Error
	return s, err
}

func (r *sessionRepositoryImpl) FindByID(ctx context.Context, id string) (*entity.Session, error) {
	s := new(entity.Session)
	err := withContext(r.DB, ctx).Where("id = ?", id).First(s).Error
	return s, err
}

func (r *sessionRepositoryImpl) FindByUserID(ctx context.Context, userID string) ([]entity.Session, error) {
	var sessions []entity.Session
	err := withContext(r.DB, ctx).
		Where("user_id = ? AND is_active = TRUE AND expires_at > NOW()", userID).
		Order("created_at DESC").Find(&sessions).Error
	return sessions, err
}

func (r *sessionRepositoryImpl) FindActiveFCMTokens(ctx context.Context, userIDs []string) ([]string, error) {
	var tokens []string
	err := withContext(r.DB, ctx).
		Model(&entity.Session{}).
		Where("user_id IN ? AND is_active = TRUE AND fcm_token != '' AND expires_at > NOW()", userIDs).
		Pluck("fcm_token", &tokens).Error
	return tokens, err
}

func (r *sessionRepositoryImpl) UpdateFCMToken(ctx context.Context, sessionID, fcmToken string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Session{}).
		Where("id = ?", sessionID).
		Update("fcm_token", fcmToken).Error
}

func (r *sessionRepositoryImpl) Revoke(ctx context.Context, id string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Session{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}

func (r *sessionRepositoryImpl) RevokeAllByUserID(ctx context.Context, userID string) error {
	return withContext(r.DB, ctx).
		Model(&entity.Session{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error
}

func accessKey(token string) string { return "access:" + token }

func (r *sessionRepositoryImpl) SetAccessToken(ctx context.Context, userID, sessionID, token string, ttl time.Duration) error {
	val := userID + ":" + sessionID
	return r.Redis.Set(ctx, accessKey(token), val, ttl).Err()
}

func (r *sessionRepositoryImpl) GetAccessToken(ctx context.Context, token string) (string, string, error) {
	val, err := r.Redis.Get(ctx, accessKey(token)).Result()
	if err != nil {
		return "", "", err
	}
	parts := splitTwo(val, ":")
	return parts[0], parts[1], nil
}

func (r *sessionRepositoryImpl) DeleteAccessToken(ctx context.Context, token string) error {
	return r.Redis.Del(ctx, accessKey(token)).Err()
}

func splitTwo(s, sep string) [2]string {
	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			return [2]string{s[:i], s[i+1:]}
		}
	}
	return [2]string{s, ""}
}

func BuildSession(
	id, userID, refreshToken string,
	deviceName, deviceOS, fcmToken string,
	expiresAt time.Time,
) *entity.Session {
	return &entity.Session{
		ID:           id,
		UserID:       userID,
		RefreshToken: refreshToken,
		DeviceName:   deviceName,
		DeviceOS:     deviceOS,
		FCMToken:     fcmToken,
		IsActive:     true,
		ExpiresAt:    expiresAt,
	}
}

var _ = fmt.Sprintf
