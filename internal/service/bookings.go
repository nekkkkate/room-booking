package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/domain"
)

type BookingRepo interface {
	Create(ctx context.Context, slotID, userID uuid.UUID, conferenceLink *string) (*domain.Booking, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	Cancel(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	ListAll(ctx context.Context, page, pageSize int) ([]*domain.Booking, int, error)
	ListMyFuture(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error)
}

type ConferenceService interface {
	CreateLink(ctx context.Context) (string, error)
}

type BookingService struct {
	repo          BookingRepo
	slotRepo      SlotRepo
	conferenceSvc ConferenceService
}

func NewBookingService(repo BookingRepo, slotRepo SlotRepo, conferenceSvc ConferenceService) *BookingService {
	return &BookingService{
		repo:          repo,
		slotRepo:      slotRepo,
		conferenceSvc: conferenceSvc,
	}
}

func (s *BookingService) Create(ctx context.Context, slotID, userID uuid.UUID, createConferenceLink bool) (*domain.Booking, error) {
	slot, err := s.slotRepo.GetByID(ctx, slotID)
	if err != nil {
		return nil, ErrNotFound
	}

	if slot.Start.Before(time.Now().UTC()) {
		return nil, ErrSlotInPast
	}

	var conferenceLink *string
	if createConferenceLink && s.conferenceSvc != nil {
		link, err := s.conferenceSvc.CreateLink(ctx)
		if err != nil {
			return nil, ErrConferenceServiceNotAvailable
		} else {
			conferenceLink = &link
		}
	}

	booking, err := s.repo.Create(ctx, slotID, userID, conferenceLink)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSlotBooked
		}
		return nil, err
	}
	return booking, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, userID uuid.UUID) (*domain.Booking, error) {
	booking, err := s.repo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, ErrNotFound
	}

	if booking.UserID != userID {
		return nil, ErrForbidden
	}

	if booking.Status == domain.BookingStatusCancelled {
		return booking, nil
	}

	return s.repo.Cancel(ctx, bookingID)
}

func (s *BookingService) ListAll(ctx context.Context, page, pageSize int) ([]*domain.Booking, int, error) {
	bookings, total, err := s.repo.ListAll(ctx, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	if bookings == nil {
		bookings = []*domain.Booking{}
	}
	return bookings, total, nil
}

func (s *BookingService) ListMyFuture(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error) {
	bookings, err := s.repo.ListMyFuture(ctx, userID)
	if err != nil {
		return nil, err
	}
	if bookings == nil {
		bookings = []*domain.Booking{}
	}
	return bookings, nil
}
