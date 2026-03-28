package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"worker-controller/internal/config"
	"worker-controller/internal/user"
	"worker-controller/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	Register(req *RegisterRequest, userAgent, ipAddress string) (*AuthResponse, error)
	Login(req *AuthRequest, userAgent, ipAddress string) (*AuthResponse, error)
	Logout(token string) error
	ValidateToken(tokenString string) (*user.User, error)
	RefreshToken(tokenString string, userAgent, ipAddress string) (*AuthResponse, error)
	GenerateToken(userID string, userAgent, ipAddress string) (*AccessToken, error)
	RevokeToken(token string) error
	RevokeAllUserTokens(userID string) error
	CleanupExpiredTokens() error
}

type service struct {
	userService user.Service
	repo        Repository
}

func NewService(userService user.Service, repo Repository) Service {
	return &service{userService: userService, repo: repo}
}

func (s *service) Register(req *RegisterRequest, userAgent, ipAddress string) (*AuthResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	existingUser, _ := s.userService.GetUserByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	if passwordErrors := utils.ValidatePasswordStrength(req.Password); len(passwordErrors) > 0 {
		return nil, fmt.Errorf("password validation failed: %v", passwordErrors)
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &user.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		IsActive: true,
	}

	if err := s.userService.CreateUser(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	accessToken, err := s.GenerateToken(user.ID, userAgent, ipAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResponse{
		User:        user.ToUserResponse(),
		AccessToken: accessToken.Token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(accessToken.ExpiresAt).Seconds()),
		ExpiresAt:   accessToken.ExpiresAt,
	}, nil
}

func (s *service) Login(req *AuthRequest, userAgent, ipAddress string) (*AuthResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	user, err := s.userService.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	accessToken, err := s.GenerateToken(user.ID, userAgent, ipAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResponse{
		User:        user.ToUserResponse(),
		AccessToken: accessToken.Token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(accessToken.ExpiresAt).Seconds()),
		ExpiresAt:   accessToken.ExpiresAt,
	}, nil
}

func (s *service) Logout(token string) error {
	return s.RevokeToken(token)
}

func (s *service) ValidateToken(tokenString string) (*user.User, error) {
	accessToken, err := s.validateAccessToken(tokenString)
	if err != nil {
		return nil, err
	}

	return &accessToken.User, nil
}

func (s *service) RefreshToken(tokenString string, userAgent, ipAddress string) (*AuthResponse, error) {
	accessToken, err := s.validateAccessToken(tokenString)
	if err != nil {
		return nil, errors.New("invalid or expired token")
	}

	if err := s.RevokeToken(tokenString); err != nil {
		return nil, fmt.Errorf("failed to revoke old token: %w", err)
	}

	newAccessToken, err := s.GenerateToken(accessToken.UserID, userAgent, ipAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to generate new token: %w", err)
	}

	return &AuthResponse{
		User:        accessToken.User.ToUserResponse(),
		AccessToken: newAccessToken.Token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(newAccessToken.ExpiresAt).Seconds()),
		ExpiresAt:   newAccessToken.ExpiresAt,
	}, nil
}

func (s *service) GenerateToken(userID string, userAgent, ipAddress string) (*AccessToken, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	token := base64.URLEncoding.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(time.Duration(config.AppConfig.Auth.TokenTTLHours) * time.Hour)

	accessToken := &AccessToken{
		Token:     token,
		UserID:    userID,
		ExpiresAt: expiresAt,
		IsRevoked: false,
		UserAgent: userAgent,
		IPAddress: ipAddress,
	}

	if err := s.repo.Create(accessToken); err != nil {
		return nil, fmt.Errorf("failed to create access token: %w", err)
	}
	accessToken, err := s.repo.LoadWithUser(accessToken.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to load token with user: %w", err)
	}

	return accessToken, nil
}

func (s *service) validateAccessToken(token string) (*AccessToken, error) {
	accessToken, err := s.repo.FindValidByToken(token, time.Now())
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid or expired token")
		}
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if !accessToken.IsValid() {
		return nil, errors.New("token is not valid")
	}

	return accessToken, nil
}

func (s *service) RevokeToken(token string) error {
	rowsAffected, err := s.repo.RevokeToken(token)
	if err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("token not found or already revoked")
	}

	return nil
}

func (s *service) RevokeAllUserTokens(userID string) error {
	if err := s.repo.RevokeAllUserTokens(userID); err != nil {
		return fmt.Errorf("failed to revoke user tokens: %w", err)
	}
	return nil
}

func (s *service) CleanupExpiredTokens() error {
	if err := s.repo.DeleteExpiredOrRevoked(time.Now()); err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}
	return nil
}
