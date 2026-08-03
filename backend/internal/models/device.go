package models

import "time"

// Device is one install belonging to an Account. Its ExpoPushToken is
// install-scoped and changes on reinstall, which is why it is not the identity.
type Device struct {
	ID            string    `json:"id"`
	AccountID     string    `json:"accountId"`
	ExpoPushToken string    `json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}
