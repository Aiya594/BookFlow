package models

type Booking struct {
	ID        int64
	ServiceID int64 //serviceProviderID
	SlotID    int64 //slotID from slot
	UserID    int64 //userID role=Customer
	Status    BookStatus
}
