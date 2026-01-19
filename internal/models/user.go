package models

import "time"

type User struct {
	ID             int64
	Name           string
	Email          string
	PasswordHashed string
	Role           Role
	Lang           string
	CreatedAt      time.Time
}
