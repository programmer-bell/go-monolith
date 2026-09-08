package handlers

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type CreateListingRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

type CreateListingResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Msg)
}

var cityRe = regexp.MustCompile(`^[a-zA-Z\s\-]+$`)

func (req CreateListingRequest) Validate() error {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return &ValidationError{Field: "title", Msg: "must not be empty"}
	}
	if n := utf8.RuneCountInString(title); n < 3 {
		return &ValidationError{Field: "title", Msg: "must be at least 3 characters"}
	}
	if n := utf8.RuneCountInString(title); n > 100 {
		return &ValidationError{Field: "title", Msg: "must be at most 100 characters"}
	}

	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		return &ValidationError{Field: "description", Msg: "must not be empty"}
	}
	if n := utf8.RuneCountInString(desc); n < 10 {
		return &ValidationError{Field: "description", Msg: "must be at least 10 characters"}
	}
	if n := utf8.RuneCountInString(desc); n > 1000 {
		return &ValidationError{Field: "description", Msg: "must be at most 1000 characters"}
	}

	if req.Price <= 0 {
		return &ValidationError{Field: "price", Msg: "must be greater than 0"}
	}
	if req.Price > 100000000 {
		return &ValidationError{Field: "price", Msg: "must be at most 100000000"}
	}

	city := strings.TrimSpace(req.City)
	if city == "" {
		return &ValidationError{Field: "city", Msg: "must not be empty"}
	}
	if n := utf8.RuneCountInString(city); n < 2 {
		return &ValidationError{Field: "city", Msg: "must be at least 2 characters"}
	}
	if n := utf8.RuneCountInString(city); n > 100 {
		return &ValidationError{Field: "city", Msg: "must be at most 100 characters"}
	}
	if !cityRe.MatchString(city) {
		return &ValidationError{Field: "city", Msg: "must contain only letters, spaces and hyphens"}
	}

	return nil
}
