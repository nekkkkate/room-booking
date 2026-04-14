package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/internal/domain"
)

var bookingColumns = []string{
	"id", "slot_id", "user_id", "status", "conference_link", "created_at",
}

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(ctx context.Context, slotID, userID uuid.UUID, conferenceLink *string) (*domain.Booking, error) {
	sql, args, err := psql.
		Insert("bookings").
		Columns("slot_id", "user_id", "status", "conference_link").
		Values(slotID, userID, "active", conferenceLink).
		Suffix("RETURNING id, slot_id, user_id, status, conference_link, created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build insert booking query: %w", err)
	}

	b := &domain.Booking{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert booking: %w", err)
	}
	return b, nil
}

func (r *BookingRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	sql, args, err := psql.
		Select(bookingColumns...).
		From("bookings").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get booking query: %w", err)
	}

	b := &domain.Booking{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("query booking by id: %w", err)
	}
	return b, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	sql, args, err := psql.
		Update("bookings").
		Set("status", "cancelled").
		Where(sq.Eq{"id": id}).
		Suffix("RETURNING id, slot_id, user_id, status, conference_link, created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build cancel booking query: %w", err)
	}

	b := &domain.Booking{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("cancel booking: %w", err)
	}
	return b, nil
}

func (r *BookingRepository) ListAll(ctx context.Context, page, pageSize int) ([]*domain.Booking, int, error) {
	offset := (page - 1) * pageSize

	countSQL, countArgs, err := psql.
		Select("COUNT(*)").
		From("bookings").
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("build count bookings query: %w", err)
	}

	var total int
	if err := r.db.QueryRow(ctx, countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	listSQL, listArgs, err := psql.
		Select(bookingColumns...).
		From("bookings").
		OrderBy("created_at DESC").
		Limit(uint64(pageSize)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("build list bookings query: %w", err)
	}

	rows, err := r.db.Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*domain.Booking
	for rows.Next() {
		b := &domain.Booking{}
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	return bookings, total, rows.Err()
}

func (r *BookingRepository) ListMyFuture(ctx context.Context, userID uuid.UUID) ([]*domain.Booking, error) {
	sql, args, err := psql.
		Select("b.id", "b.slot_id", "b.user_id", "b.status", "b.conference_link", "b.created_at").
		From("bookings b").
		Join("slots s ON s.id = b.slot_id").
		Where(sq.Eq{"b.user_id": userID}).
		Where("s.start_at >= NOW()").
		OrderBy("s.start_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list my bookings query: %w", err)
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query my bookings: %w", err)
	}
	defer rows.Close()

	var bookings []*domain.Booking
	for rows.Next() {
		b := &domain.Booking{}
		if err := rows.Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.ConferenceLink, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}
