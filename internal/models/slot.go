package models

import "time"

type Slot struct {
	ID          int64
	ServiceID   int64 //ServiceProviderID
	Date        time.Time
	IsAvailable bool
	StartTime   time.Time
	EndTime     time.Time
}
