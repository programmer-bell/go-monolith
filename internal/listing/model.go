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

type BrowseFilter struct {
	Query    string
	City     string
	Category string
	MinPrice int64
	MaxPrice int64
	Sort     string
	Limit    int
	Cursor   string
}
