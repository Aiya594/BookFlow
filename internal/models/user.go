package models

import "time"

type User struct {
	ID                        int64
	Name                      string
	Email                     string
	PasswordHashed            string
	Role                      Role
	Lang                      string
	EmailVerified             bool
	EmailVerificationCodeHash string
	EmailVerificationExpires  *time.Time
	CreatedAt                 time.Time
}
