package listing

import "time"

type Listing struct {
	ID          string
	Title       string
	Description string
	Price       int64
	City        string
	Status      string
	Version     int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	OwnerID     *string
	CategoryID  *string
}
