package store

import (
	"errors"
	"sync"
	"time"

	"github.com/addison-ch/pingpong/backend/internal/models"
	"github.com/addison-ch/pingpong/backend/internal/util"
)

var ErrNotFound = errors.New("account not found")

// MemoryStore is an in-memory Store implementation for local development.
// TODO: replace with a persistent implementation (e.g. Postgres) before prod.
type MemoryStore struct {
	mu       sync.RWMutex
	accounts map[string]models.Account  // keyed by token
	devices  map[string][]models.Device // keyed by account ID
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		accounts: make(map[string]models.Account),
		devices:  make(map[string][]models.Device),
	}
}

func (s *MemoryStore) CreateAccount(expoPushToken string) (models.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	a := models.Account{
		ID:        util.NewID(),
		Token:     util.NewID(),
		CreatedAt: time.Now(),
	}
	s.accounts[a.Token] = a
	s.devices[a.ID] = []models.Device{newDevice(a.ID, expoPushToken)}
	return a, nil
}

func (s *MemoryStore) GetAccountByToken(token string) (models.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.accounts[token]
	if !ok {
		return models.Account{}, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) AddDevice(accountID, expoPushToken string) (models.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	d := newDevice(accountID, expoPushToken)
	s.devices[accountID] = append(s.devices[accountID], d)
	return d, nil
}

func (s *MemoryStore) ListDevices(accountID string) ([]models.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.devices[accountID], nil
}

func (s *MemoryStore) AccountCount() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.accounts), nil
}

func newDevice(accountID, expoPushToken string) models.Device {
	return models.Device{
		ID:            util.NewID(),
		AccountID:     accountID,
		ExpoPushToken: expoPushToken,
		CreatedAt:     time.Now(),
	}
}
