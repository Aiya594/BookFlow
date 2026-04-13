package services

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrInvalidPassword     = errors.New("invalid password")
	ErrSlotMismatch        = errors.New("slot does not belong to service")
	ErrSlotNotAvailable    = errors.New("slot not available")
	ErrInvalidTransition   = errors.New("invalid status transition")
	ErrForbidden           = errors.New("forbidden")
	ErrDuplicateService    = errors.New("duplicate service")
	ErrHaveBookings        = errors.New("service has bookings")
	ErrEmailNotVerified    = errors.New("email is not verified")
	ErrVerificationInvalid = errors.New("invalid verification code")
	ErrVerificationExpired = errors.New("verification code expired")
)
