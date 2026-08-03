package store

import "github.com/addison-ch/pingpong/backend/internal/models"

type Store interface {
	// CreateAccount creates an account and registers its first device.
	CreateAccount(expoPushToken string) (models.Account, error)
	GetAccountByToken(token string) (models.Account, error)
	// AddDevice attaches another device to an existing account. No endpoint
	// exposes this yet — doing so requires proving account ownership.
	AddDevice(accountID, expoPushToken string) (models.Device, error)
	ListDevices(accountID string) ([]models.Device, error)
	AccountCount() (int, error)
}
