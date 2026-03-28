package user

import (
	"errors"
	"strings"
	"worker-controller/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	CreateUser(user *User) error
	GetUserByID(id string) (*User, error)
	GetUserByEmail(email string) (*User, error)
	GetAllUsers() ([]User, error)
	UpdateUser(id string, user *User) error
	DeleteUser(id string) error
}

type userService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(user *User) error {
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))

	if user.Name == "" || user.Email == "" || strings.TrimSpace(user.Password) == "" {
		return errors.New("name, email, and password are required")
	}

	if !isBcryptHash(user.Password) {
		if passwordErrors := utils.ValidatePasswordStrength(user.Password); len(passwordErrors) > 0 {
			return errors.New("password does not meet strength requirements")
		}

		hashedPassword, err := utils.HashPassword(user.Password)
		if err != nil {
			return errors.New("failed to hash password")
		}
		user.Password = hashedPassword
	}

	return s.repo.Create(user)
}

func (s *userService) GetUserByID(id string) (*User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *userService) GetUserByEmail(email string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *userService) GetAllUsers() ([]User, error) {
	return s.repo.FindAll()
}

func (s *userService) UpdateUser(id string, user *User) error {
	if user.Email != "" {
		user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	}

	if strings.TrimSpace(user.Password) != "" && !isBcryptHash(user.Password) {
		if passwordErrors := utils.ValidatePasswordStrength(user.Password); len(passwordErrors) > 0 {
			return errors.New("password does not meet strength requirements")
		}

		hashedPassword, err := utils.HashPassword(user.Password)
		if err != nil {
			return errors.New("failed to hash password")
		}
		user.Password = hashedPassword
	}

	existingUser, err := s.GetUserByID(id)
	if err != nil {
		return err
	}
	return s.repo.Update(existingUser, user)
}

func isBcryptHash(password string) bool {
	return strings.HasPrefix(password, "$2a$") || strings.HasPrefix(password, "$2b$") || strings.HasPrefix(password, "$2y$")
}

func (s *userService) DeleteUser(id string) error {
	rowsAffected, err := s.repo.DeleteByID(id)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}
