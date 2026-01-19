package models

type BookStatus string

const (
	Pending   BookStatus = "Pending"
	Confirmed BookStatus = "Confirmed"
	Cancelled BookStatus = "Cancelled"
)
