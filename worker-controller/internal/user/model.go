package user

import (
	"time"
	"worker-controller/internal/common"
)

type User struct {
	common.BaseModel
	Name     string `json:"name" gorm:"not null" validate:"omitempty,min=2,max=100"`
	Email    string `json:"email" gorm:"unique;not null" validate:"omitempty,email"`
	Password string `json:"-" gorm:"not null" validate:"omitempty,min=6,max=128"`
	IsActive bool   `json:"is_active" gorm:"default:true"`
}

type UserResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) ToUserResponse() UserResponse {
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
