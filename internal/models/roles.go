package models

type Role string

const (
	Customer Role = "client"
	Provider Role = "provider"
	Admin    Role = "admin"
)
