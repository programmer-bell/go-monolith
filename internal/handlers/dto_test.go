package handlers

import "testing"

func TestCreateListingRequestValidate(t *testing.T) {
	tests := []struct {
		name  string
		req   CreateListingRequest
		field string
	}{
		{"empty title", CreateListingRequest{Description: "a valid description", Price: 100, City: "Delhi"}, "title"},
		{"short description", CreateListingRequest{Title: "Phone", Description: "short", Price: 100, City: "Delhi"}, "description"},
		{"zero price", CreateListingRequest{Title: "Phone", Description: "a valid description", Price: 0, City: "Delhi"}, "price"},
		{"invalid city", CreateListingRequest{Title: "Phone", Description: "a valid description", Price: 100, City: "123"}, "city"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			verr, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("Validate() error = %v, want ValidationError", err)
			}
			if verr.Field != tt.field {
				t.Fatalf("field = %q, want %q", verr.Field, tt.field)
			}
		})
	}
}

func TestCreateListingRequestValidateTrimsButDoesNotMutate(t *testing.T) {
	req := CreateListingRequest{
		Title:       "  Phone  ",
		Description: "  A valid description  ",
		Price:       100,
		City:        "  Delhi  ",
	}
	if err := req.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if req.Title != "  Phone  " {
		t.Fatalf("Validate mutated title: %q", req.Title)
	}
}
