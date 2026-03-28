package user

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

type mockRepository struct {
	createFn      func(user *User) error
	findByIDFn    func(id string) (*User, error)
	findByEmailFn func(email string) (*User, error)
	findAllFn     func() ([]User, error)
	updateFn      func(existing *User, updates *User) error
	deleteByIDFn  func(id string) (int64, error)
}

func (m *mockRepository) Create(user *User) error {
	return m.createFn(user)
}

func (m *mockRepository) FindByID(id string) (*User, error) {
	return m.findByIDFn(id)
}

func (m *mockRepository) FindByEmail(email string) (*User, error) {
	return m.findByEmailFn(email)
}

func (m *mockRepository) FindAll() ([]User, error) {
	return m.findAllFn()
}

func (m *mockRepository) Update(existing *User, updates *User) error {
	return m.updateFn(existing, updates)
}

func (m *mockRepository) DeleteByID(id string) (int64, error) {
	return m.deleteByIDFn(id)
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		createFn:      func(user *User) error { return nil },
		findByIDFn:    func(id string) (*User, error) { return nil, nil },
		findByEmailFn: func(email string) (*User, error) { return nil, nil },
		findAllFn:     func() ([]User, error) { return nil, nil },
		updateFn:      func(existing *User, updates *User) error { return nil },
		deleteByIDFn:  func(id string) (int64, error) { return 0, nil },
	}
}

func TestService_CreateUser_Validation(t *testing.T) {
	repo := newMockRepository()

	svc := NewService(repo)

	if err := svc.CreateUser(&User{Name: "", Email: ""}); err == nil {
		t.Fatalf("expected validation error, got nil")
	}
}

func TestService_GetUserByID_NotFound(t *testing.T) {
	repo := newMockRepository()
	repo.findByIDFn = func(id string) (*User, error) { return nil, gorm.ErrRecordNotFound }

	svc := NewService(repo)

	_, err := svc.GetUserByID("01956f3d-8a6f-7c4a-9b5d-176a1f9f25a0")
	if err == nil || err.Error() != "user not found" {
		t.Fatalf("expected user not found error, got %v", err)
	}
}

func TestService_DeleteUser_NotFound(t *testing.T) {
	repo := newMockRepository()
	repo.findByIDFn = func(id string) (*User, error) { return nil, errors.New("not used") }

	svc := NewService(repo)

	err := svc.DeleteUser("01956f3d-8a6f-7c4a-9b5d-176a1f9f25a0")
	if err == nil || err.Error() != "user not found" {
		t.Fatalf("expected user not found error, got %v", err)
	}
}
