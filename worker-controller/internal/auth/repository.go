package auth

import (
	"time"

	"gorm.io/gorm"
)

type Repository interface {
	Create(token *AccessToken) error
	FindValidByToken(token string, now time.Time) (*AccessToken, error)
	LoadWithUser(id string) (*AccessToken, error)
	RevokeToken(token string) (int64, error)
	RevokeAllUserTokens(userID string) error
	DeleteExpiredOrRevoked(now time.Time) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(token *AccessToken) error {
	return r.db.Create(token).Error
}

func (r *repository) FindValidByToken(token string, now time.Time) (*AccessToken, error) {
	var accessToken AccessToken
	err := r.db.Preload("User").Where(
		"token = ? AND is_revoked = ? AND expires_at > ?",
		token,
		false,
		now,
	).First(&accessToken).Error
	if err != nil {
		return nil, err
	}
	return &accessToken, nil
}

func (r *repository) LoadWithUser(id string) (*AccessToken, error) {
	var accessToken AccessToken
	err := r.db.Preload("User").Where("id = ?", id).First(&accessToken).Error
	if err != nil {
		return nil, err
	}
	return &accessToken, nil
}

func (r *repository) RevokeToken(token string) (int64, error) {
	result := r.db.Model(&AccessToken{}).
		Where("token = ? AND is_revoked = ?", token, false).
		Update("is_revoked", true)
	return result.RowsAffected, result.Error
}

func (r *repository) RevokeAllUserTokens(userID string) error {
	result := r.db.Model(&AccessToken{}).
		Where("user_id = ? AND is_revoked = ?", userID, false).
		Update("is_revoked", true)
	return result.Error
}

func (r *repository) DeleteExpiredOrRevoked(now time.Time) error {
	result := r.db.Where("expires_at < ? OR is_revoked = ?", now, true).
		Delete(&AccessToken{})
	return result.Error
}
