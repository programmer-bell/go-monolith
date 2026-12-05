package listing

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

type CreateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
}

type StatusRequest struct {
	Status string `json:"status"`
}

type PatchRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Price       *int64  `json:"price"`
	City        *string `json:"city"`
	Version     int64   `json:"version"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

var cityPattern = regexp.MustCompile(`^[a-zA-Z\s\-]+$`)

func (r CreateRequest) Validate() error {
	title := strings.TrimSpace(r.Title)
	if title == "" {
		return &ValidationError{"title", "must not be empty"}
	}
	if n := utf8.RuneCountInString(title); n < 3 || n > 100 {
		return &ValidationError{"title", "must be between 3 and 100 characters"}
	}
	description := strings.TrimSpace(r.Description)
	if n := utf8.RuneCountInString(description); n < 10 || n > 1000 {
		return &ValidationError{"description", "must be between 10 and 1000 characters"}
	}
	if r.Price <= 0 || r.Price > 100000000 {
		return &ValidationError{"price", "must be greater than 0 and at most 100000000"}
	}
	city := strings.TrimSpace(r.City)
	if city == "" || utf8.RuneCountInString(city) < 2 || utf8.RuneCountInString(city) > 100 {
		return &ValidationError{"city", "must be between 2 and 100 characters"}
	}
	if !cityPattern.MatchString(city) {
		return &ValidationError{"city", "must contain only letters, spaces and hyphens"}
	}
	return nil
}

func (r PatchRequest) Validate() error {
	if r.Version < 1 {
		return &ValidationError{"version", "must be at least 1"}
	}
	if r.Title != nil {
		n := utf8.RuneCountInString(strings.TrimSpace(*r.Title))
		if n < 3 || n > 100 {
			return &ValidationError{"title", "must be between 3 and 100 characters"}
		}
	}
	if r.Description != nil {
		n := utf8.RuneCountInString(strings.TrimSpace(*r.Description))
		if n < 10 || n > 1000 {
			return &ValidationError{"description", "must be between 10 and 1000 characters"}
		}
	}
	if r.Price != nil && (*r.Price <= 0 || *r.Price > 100000000) {
		return &ValidationError{"price", "must be greater than 0 and at most 100000000"}
	}
	if r.City != nil {
		city := strings.TrimSpace(*r.City)
		n := utf8.RuneCountInString(city)
		if n < 2 || n > 100 || !cityPattern.MatchString(city) {
			return &ValidationError{"city", "must contain 2 to 100 letters, spaces or hyphens"}
		}
	}
	return nil
}

var ErrNotFound = errors.New("listing not found")
var ErrConflict = errors.New("listing version conflict")
