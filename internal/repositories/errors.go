package repositories

import "errors"

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrNotFound          = errors.New("not found")
	// slot cannot be updated/deleted because it already has a confirmed booking
	ErrSlotLocked = errors.New("slot is locked (already booked)")
)
