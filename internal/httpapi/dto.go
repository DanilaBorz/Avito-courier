package httpapi

import (
	"regexp"
	"strings"

	"service-courier/internal/apperr"
)

var (
	phoneRx = regexp.MustCompile(`^(?:\+7|8)\d{10}$`)
	nameRx  = regexp.MustCompile(`^[A-Za-zА-Яа-яЁё][A-Za-zА-Яа-яЁё \-]{1,49}$`)
)

func normalize(s string) string { return strings.TrimSpace(s) }

func normalizePtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := normalize(*p)
	return &v
}

func validStatus(s string) bool {
	switch s {
	case "available", "busy", "paused":
		return true
	default:
		return false
	}
}

type CreateCourierRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}

func (r *CreateCourierRequest) Validate() error {
	r.Name = normalize(r.Name)
	r.Phone = normalize(r.Phone)
	r.Status = normalize(r.Status)

	if !nameRx.MatchString(r.Name) || !phoneRx.MatchString(r.Phone) || !validStatus(r.Status) {
		return apperr.ErrValidation
	}
	return nil
}

type UpdateCourierRequest struct {
	ID     int64   `json:"id"`
	Name   *string `json:"name,omitempty"`
	Phone  *string `json:"phone,omitempty"`
	Status *string `json:"status,omitempty"`
}

func (r *UpdateCourierRequest) Validate() error {
	if r.ID <= 0 {
		return apperr.ErrValidation
	}
	if r.Name == nil && r.Phone == nil && r.Status == nil {
		return apperr.ErrValidation
	}

	r.Name = normalizePtr(r.Name)
	r.Phone = normalizePtr(r.Phone)
	r.Status = normalizePtr(r.Status)

	if r.Name != nil && !nameRx.MatchString(*r.Name) {
		return apperr.ErrValidation
	}
	if r.Phone != nil && !phoneRx.MatchString(*r.Phone) {
		return apperr.ErrValidation
	}
	if r.Status != nil && !validStatus(*r.Status) {
		return apperr.ErrValidation
	}
	return nil
}

type courierResponse struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}
