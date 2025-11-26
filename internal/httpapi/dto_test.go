package httpapi

import (
	"errors"
	"testing"

	"service-courier/internal/apperr"
)

func TestUpdateCourierRequest_Validate_AllNilFields(t *testing.T) {
	r := UpdateCourierRequest{
		ID: 1,
	}

	err := r.Validate()
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestUpdateCourierRequest_Validate_InvalidName(t *testing.T) {
	name := "A"

	r := UpdateCourierRequest{
		ID:   1,
		Name: &name,
	}

	err := r.Validate()
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid name, got %v", err)
	}
}

func TestUpdateCourierRequest_Validate_InvalidPhone(t *testing.T) {
	phone := "123"

	r := UpdateCourierRequest{
		ID:    1,
		Phone: &phone,
	}

	err := r.Validate()
	if !errors.Is(err, apperr.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid phone, got %v", err)
	}
}
