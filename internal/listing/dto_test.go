package listing

import "testing"

func TestCreateRequestValidation(t *testing.T) {
	valid := CreateRequest{Title: "Phone", Description: "A good used phone", Price: 1000, City: "Delhi"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	tests := []struct {
		name  string
		req   CreateRequest
		field string
	}{
		{"title", CreateRequest{Description: "A good used phone", Price: 1000, City: "Delhi"}, "title"},
		{"description", CreateRequest{Title: "Phone", Description: "short", Price: 1000, City: "Delhi"}, "description"},
		{"price", CreateRequest{Title: "Phone", Description: "A good used phone", Price: 0, City: "Delhi"}, "price"},
		{"city", CreateRequest{Title: "Phone", Description: "A good used phone", Price: 1000, City: "12"}, "city"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			verr, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("Validate() error = %v", err)
			}
			if verr.Field != tt.field {
				t.Fatalf("field = %q, want %q", verr.Field, tt.field)
			}
		})
	}
}
