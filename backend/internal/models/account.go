package models

import "time"

// Account owns the ping URL and one or more Devices. The URL is tied to the
// Account rather than a device so it survives reinstalls and new phones.
type Account struct {
	ID        string    `json:"id"`
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"createdAt"`
}
