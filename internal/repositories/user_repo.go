package repositories

import "github.com/garvishtayal/go_basic/internal/domain"

// UserRepository defines the contract for user data operations.
// Any storage implementation (memory, postgres via GORM, etc.)
// must satisfy this interface.
type UserRepository interface {
	Create(user domain.User) error
	FindAll() ([]domain.User, error)
}
