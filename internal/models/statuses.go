package models

type BookStatus string

const (
	Pending   BookStatus = "pending"
	Confirmed BookStatus = "confirmed"
	Cancelled BookStatus = "cancelled"
)
