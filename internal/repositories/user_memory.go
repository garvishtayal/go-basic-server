package repositories

import (
	"sync"

	"github.com/garvishtayal/go_basic/internal/domain"
)

// UserMemoryRepository stores users in memory (slice)
// protected by a mutex for concurrent access
type UserMemoryRepository struct {
	mu    sync.Mutex
	users []domain.User
}

// NewUserMemoryRepository creates a new in-memory user repository
func NewUserMemoryRepository() *UserMemoryRepository {
	return &UserMemoryRepository{
		users: make([]domain.User, 0),
	}
}

// Create adds a new user to memory
func (r *UserMemoryRepository) Create(user domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users = append(r.users, user)
	return nil
}

// FindAll returns all users from memory
func (r *UserMemoryRepository) FindAll() ([]domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// return a copy to avoid external mutation
	usersCopy := make([]domain.User, len(r.users))
	copy(usersCopy, r.users)

	return usersCopy, nil
}
