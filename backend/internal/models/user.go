package models

import "time"

type User struct {
	ID            string    `json:"id"`
	Token         string    `json:"token"`
	ExpoPushToken string    `json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}
