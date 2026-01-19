package models

import "time"

type ServiceProvider struct {
	ID          int64
	ProviderID  int64 //UserID role=Provider
	Name        string
	Type        string
	Description string
	Locale      string
	CreatedAt   time.Time
}
