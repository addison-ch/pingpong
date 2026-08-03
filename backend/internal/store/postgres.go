package store

import (
	"database/sql"

	"github.com/addison-ch/pingpong/backend/internal/models"
	// TODO: import a driver, e.g. _ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresStore is the persistent Store implementation.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(databaseURL string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	return &PostgresStore{db: db}, nil
}

// TODO: INSERT INTO accounts + devices in one transaction.
func (s *PostgresStore) CreateAccount(expoPushToken string) (models.Account, error) {
	return models.Account{}, nil
}

// TODO: SELECT ... FROM accounts WHERE token = $1
func (s *PostgresStore) GetAccountByToken(token string) (models.Account, error) {
	return models.Account{}, ErrNotFound
}

// TODO: INSERT INTO devices (id, account_id, expo_push_token) ...
func (s *PostgresStore) AddDevice(accountID, expoPushToken string) (models.Device, error) {
	return models.Device{}, nil
}

// TODO: SELECT ... FROM devices WHERE account_id = $1
func (s *PostgresStore) ListDevices(accountID string) ([]models.Device, error) {
	return nil, nil
}

// TODO: SELECT COUNT(*) FROM accounts
func (s *PostgresStore) AccountCount() (int, error) {
	return 0, nil
}
