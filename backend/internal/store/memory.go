package store

import (
	"errors"
	"sync"
	"time"

	"github.com/addison-ch/pingpong/backend/internal/models"
	"github.com/addison-ch/pingpong/backend/internal/util"
)

var ErrNotFound = errors.New("user not found")

// MemoryStore is an in-memory Store implementation for local development.
// TODO: replace with a persistent implementation (e.g. Postgres) before prod.
type MemoryStore struct {
	mu    sync.RWMutex
	users map[string]models.User // keyed by token
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{users: make(map[string]models.User)}
}

func (s *MemoryStore) CreateUser(expoPushToken string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u := models.User{
		ID:            util.NewID(),
		Token:         util.NewID(),
		ExpoPushToken: expoPushToken,
		CreatedAt:     time.Now(),
	}
	s.users[u.Token] = u
	return u, nil
}

func (s *MemoryStore) GetUserByToken(token string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[token]
	if !ok {
		return models.User{}, ErrNotFound
	}
	return u, nil
}

func (s *MemoryStore) UserCount() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.users), nil
}
