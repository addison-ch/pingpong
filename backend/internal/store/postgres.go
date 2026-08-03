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

// TODO: INSERT INTO users (id, token, expo_push_token) ... RETURNING ...
func (s *PostgresStore) CreateUser(expoPushToken string) (models.User, error) {
	return models.User{}, nil
}

// TODO: SELECT ... FROM users WHERE token = $1
func (s *PostgresStore) GetUserByToken(token string) (models.User, error) {
	return models.User{}, ErrNotFound
}

// TODO: SELECT COUNT(*) FROM users
func (s *PostgresStore) UserCount() (int, error) {
	return 0, nil
}
