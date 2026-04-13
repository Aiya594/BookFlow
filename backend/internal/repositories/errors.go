package repositories

import "errors"

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrNotFound          = errors.New("not found")
	// slot cannot be updated/deleted because it already has a confirmed booking
	ErrSlotLocked = errors.New("slot is locked (already booked)")
	// a slot with the same start_time already exists for this service
	ErrSlotDuplicateStart = errors.New("slot with same start_time already exists")
)
