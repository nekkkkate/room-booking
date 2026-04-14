package service

import (
	"context"

	"github.com/google/uuid"

	"room-booking/internal/domain"
)

type RoomRepo interface {
	Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error)
	List(ctx context.Context) ([]*domain.Room, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Room, error)
}

type RoomService struct {
	repo RoomRepo
}

func NewRoomService(repo RoomRepo) *RoomService {
	return &RoomService{
		repo: repo,
	}
}

func (s *RoomService) Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	return s.repo.Create(ctx, name, description, capacity)
}

func (s *RoomService) List(ctx context.Context) ([]*domain.Room, error) {
	rooms, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	if rooms == nil {
		rooms = []*domain.Room{}
	}
	return rooms, nil
}
