package store

import "github.com/addison-ch/pingpong/backend/internal/models"

type Store interface {
	CreateUser(expoPushToken string) (models.User, error)
	GetUserByToken(token string) (models.User, error)
	UserCount() (int, error)
}
