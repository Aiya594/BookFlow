package models

import "time"

type ServiceProvider struct {
	ID          int64     `json:"id"`
	ProviderID  int64     `json:"provider_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Location    string    `json:"location"`
	CreatedAt   time.Time `json:"created_at"`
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
