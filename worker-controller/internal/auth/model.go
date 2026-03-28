package auth

import (
	"time"
	"worker-controller/internal/common"
	"worker-controller/internal/user"
)

// AccessToken model
type AccessToken struct {
	common.BaseModel
	Token     string    `json:"token" gorm:"unique;not null;index"`
	UserID    string    `json:"user_id" gorm:"type:uuid;not null;index"`
	User      user.User `json:"user" gorm:"foreignKey:UserID"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null;index"`
	IsRevoked bool      `json:"is_revoked" gorm:"default:false;index"`
	UserAgent string    `json:"user_agent" gorm:"type:text"`
	IPAddress string    `json:"ip_address" gorm:"type:varchar(45)"`
}

func (at *AccessToken) IsValid() bool {
	return !at.IsRevoked && time.Now().Before(at.ExpiresAt)
}

func (at *AccessToken) Revoke() {
	at.IsRevoked = true
}

// Request and Response structs
type AuthRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6,max=128"`
}

type AuthResponse struct {
	User        user.UserResponse `json:"user"`
	AccessToken string            `json:"access_token"`
	TokenType   string            `json:"token_type"`
	ExpiresIn   int64             `json:"expires_in"`
	ExpiresAt   time.Time         `json:"expires_at"`
}
