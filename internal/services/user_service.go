package services

import (
	"errors"

	"github.com/garvishtayal/go_basic/internal/domain"
	"github.com/garvishtayal/go_basic/internal/repositories"
)

// UserService contains business logic related to users
type UserService struct {
	repo repositories.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// CreateUser handles business logic for creating a user
func (s *UserService) CreateUser(user domain.User) error {
	// basic validation (business rules)
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}

	return s.repo.Create(user)
}

// GetAllUsers returns all users
func (s *UserService) GetAllUsers() ([]domain.User, error) {
	return s.repo.FindAll()
}
