package service

import "errors"

var (
	ErrNotFound                      = errors.New("not found")
	ErrAlreadyExists                 = errors.New("already exists")
	ErrSlotBooked                    = errors.New("slot already booked")
	ErrForbidden                     = errors.New("forbidden")
	ErrSlotInPast                    = errors.New("slot is in the past")
	ErrInvalidRequest                = errors.New("invalid request")
	ErrConferenceServiceNotAvailable = errors.New("conference service is not available")
)
