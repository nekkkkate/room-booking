package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"room-booking/internal/domain"
)

type SlotRepo interface {
	ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*domain.Slot, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error)
}

type SlotService struct {
	repo     SlotRepo
	roomRepo RoomRepo
}

func NewSlotService(repo SlotRepo, roomRepo RoomRepo) *SlotService {
	return &SlotService{
		repo:     repo,
		roomRepo: roomRepo,
	}
}

func (s *SlotService) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*domain.Slot, error) {
	_, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, ErrNotFound
	}
	slots, err := s.repo.ListAvailable(ctx, roomID, date)
	if err != nil {
		return nil, err
	}
	if slots == nil {
		slots = []*domain.Slot{}
	}
	return slots, nil
}
