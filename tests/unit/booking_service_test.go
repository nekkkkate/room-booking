package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"room-booking/internal/domain"
	"room-booking/internal/service"
)

type mockSlotRepo struct{ mock.Mock }

func (m *mockSlotRepo) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*domain.Slot, error) {
	args := m.Called(ctx, roomID, date)
	return args.Get(0).([]*domain.Slot), args.Error(1)
}

func (m *mockSlotRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Slot), args.Error(1)
}

type mockBookingRepo struct{ mock.Mock }

func (m *mockBookingRepo) Create(ctx context.Context, slotID, userID uuid.UUID, conferenceLink *string) (*domain.Booking, error) {
	args := m.Called(ctx, slotID, userID, conferenceLink)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) Cancel(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Booking), args.Error(1)
}

func (m *mockBookingRepo) ListAll(ctx context.Context, page, pageSize int) ([]*domain.Booking, int, error) {
	args := m.Called(ctx, page, pageSize)
	return args.Get(0).([]*domain.Booking), args.Int(1), args.Error(2)
}

func (m *mockBookingRepo) ListMyFuture(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*domain.Booking), args.Error(1)
}

func futureSlot() *domain.Slot {
	return &domain.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().Add(time.Hour),
		End:    time.Now().Add(90 * time.Minute),
	}
}

func pastSlot() *domain.Slot {
	return &domain.Slot{
		ID:     uuid.New(),
		RoomID: uuid.New(),
		Start:  time.Now().Add(-2 * time.Hour),
		End:    time.Now().Add(-90 * time.Minute),
	}
}

func newBookingSvc(br *mockBookingRepo, sr *mockSlotRepo) *service.BookingService {
	return service.NewBookingService(br, sr, nil)
}

func TestBookingService_Create_Success(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	slot := futureSlot()
	userID := uuid.New()
	expected := &domain.Booking{ID: uuid.New(), SlotID: slot.ID, UserID: userID, Status: domain.BookingStatusActive}

	slotRepo.On("GetByID", mock.Anything, slot.ID).Return(slot, nil)
	bookRepo.On("Create", mock.Anything, slot.ID, userID, (*string)(nil)).Return(expected, nil)

	booking, err := svc.Create(context.Background(), slot.ID, userID, false)
	require.NoError(t, err)
	assert.Equal(t, expected, booking)
	slotRepo.AssertExpectations(t)
	bookRepo.AssertExpectations(t)
}

func TestBookingService_Create_SlotNotFound(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	slotID := uuid.New()
	slotRepo.On("GetByID", mock.Anything, slotID).Return(nil, errors.New("not found"))

	_, err := svc.Create(context.Background(), slotID, uuid.New(), false)
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestBookingService_Create_SlotInPast(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	slot := pastSlot()
	slotRepo.On("GetByID", mock.Anything, slot.ID).Return(slot, nil)

	_, err := svc.Create(context.Background(), slot.ID, uuid.New(), false)
	assert.ErrorIs(t, err, service.ErrSlotInPast)
}

func TestBookingService_Create_SlotAlreadyBooked(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	slot := futureSlot()
	userID := uuid.New()

	uniqueErr := &pgconn.PgError{Code: "23505"}
	slotRepo.On("GetByID", mock.Anything, slot.ID).Return(slot, nil)
	bookRepo.On("Create", mock.Anything, slot.ID, userID, (*string)(nil)).Return(nil, uniqueErr)

	_, err := svc.Create(context.Background(), slot.ID, userID, false)
	assert.ErrorIs(t, err, service.ErrSlotBooked)
}

func TestBookingService_Cancel_Success(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	userID := uuid.New()
	bookingID := uuid.New()
	active := &domain.Booking{ID: bookingID, UserID: userID, Status: domain.BookingStatusActive}
	cancelled := &domain.Booking{ID: bookingID, UserID: userID, Status: domain.BookingStatusCancelled}

	bookRepo.On("GetByID", mock.Anything, bookingID).Return(active, nil)
	bookRepo.On("Cancel", mock.Anything, bookingID).Return(cancelled, nil)

	result, err := svc.Cancel(context.Background(), bookingID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusCancelled, result.Status)
}

func TestBookingService_Cancel_Idempotent(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	userID := uuid.New()
	bookingID := uuid.New()
	cancelled := &domain.Booking{ID: bookingID, UserID: userID, Status: domain.BookingStatusCancelled}

	bookRepo.On("GetByID", mock.Anything, bookingID).Return(cancelled, nil)

	result, err := svc.Cancel(context.Background(), bookingID, userID)
	require.NoError(t, err)
	assert.Equal(t, domain.BookingStatusCancelled, result.Status)
	bookRepo.AssertNotCalled(t, "Cancel")
}

func TestBookingService_Cancel_Forbidden(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	ownerID := uuid.New()
	otherID := uuid.New()
	bookingID := uuid.New()
	active := &domain.Booking{ID: bookingID, UserID: ownerID, Status: domain.BookingStatusActive}

	bookRepo.On("GetByID", mock.Anything, bookingID).Return(active, nil)

	_, err := svc.Cancel(context.Background(), bookingID, otherID)
	assert.ErrorIs(t, err, service.ErrForbidden)
}

func TestBookingService_Cancel_NotFound(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	bookingID := uuid.New()
	bookRepo.On("GetByID", mock.Anything, bookingID).Return(nil, errors.New("not found"))

	_, err := svc.Cancel(context.Background(), bookingID, uuid.New())
	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestBookingService_ListAll_EmptyResult(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	bookRepo.On("ListAll", mock.Anything, 1, 20).Return([]*domain.Booking{}, 0, nil)

	bookings, total, err := svc.ListAll(context.Background(), 1, 20)
	require.NoError(t, err)
	assert.Empty(t, bookings)
	assert.Equal(t, 0, total)
}

func TestBookingService_ListMyFuture_EmptyResult(t *testing.T) {
	slotRepo := new(mockSlotRepo)
	bookRepo := new(mockBookingRepo)
	svc := newBookingSvc(bookRepo, slotRepo)

	userID := uuid.New()
	bookRepo.On("ListMyFuture", mock.Anything, userID).Return([]*domain.Booking{}, nil)

	bookings, err := svc.ListMyFuture(context.Background(), userID)
	require.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.Empty(t, bookings)
}
