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

type ServiceFilter struct {
	Query      *string
	Type       *string
	Location   *string
	ProviderID *int64
	MinPrice   *float64
	MaxPrice   *float64
	Limit      int
	Offset     int
}
