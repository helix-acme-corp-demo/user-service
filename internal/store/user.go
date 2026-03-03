package store

import (
	"sync"
	"time"

	"github.com/helix-acme-corp-demo/user-service/internal/domain"
)

// Store is an in-memory user store with thread-safe access.
type Store struct {
	mu     sync.RWMutex
	users  map[string]*domain.User
	emails map[string]string // email -> user ID index
}

// New creates a Store seeded with a default admin user.
func New() *Store {
	s := &Store{
		users:  make(map[string]*domain.User),
		emails: make(map[string]string),
	}

	admin := &domain.User{
		ID:        "admin-001",
		Email:     "admin@acme.corp",
		Name:      "Admin",
		Role:      "admin",
		Password:  "admin123",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.Save(admin)

	return s
}

// Save stores a user and updates the email index.
func (s *Store) Save(u *domain.User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.ID] = u
	s.emails[u.Email] = u.ID
}

// Find returns a user by ID.
func (s *Store) Find(id string) (*domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	return u, ok
}

// FindByEmail returns a user by email address.
func (s *Store) FindByEmail(email string) (*domain.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.emails[email]
	if !ok {
		return nil, false
	}
	u, ok := s.users[id]
	return u, ok
}

// All returns all users in the store.
func (s *Store) All() []*domain.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*domain.User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

// Delete removes a user by ID from the store and email index.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u, ok := s.users[id]; ok {
		delete(s.emails, u.Email)
	}
	delete(s.users, id)
}
