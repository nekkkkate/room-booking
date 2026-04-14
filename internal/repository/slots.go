package repository

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/internal/domain"
)

type SlotRepository struct {
	db *pgxpool.Pool
}

func NewSlotRepository(db *pgxpool.Pool) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) ListAvailable(ctx context.Context, roomID uuid.UUID, date time.Time) ([]*domain.Slot, error) {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	noActiveBooking := sq.Expr(
		"NOT EXISTS (SELECT 1 FROM bookings b WHERE b.slot_id = s.id AND b.status = 'active')",
	)

	sql, args, err := psql.
		Select("s.id", "s.room_id", "s.start_at", "s.end_at").
		From("slots s").
		Where(sq.Eq{"s.room_id": roomID}).
		Where(sq.GtOrEq{"s.start_at": dayStart}).
		Where(sq.Lt{"s.start_at": dayEnd}).
		Where(noActiveBooking).
		OrderBy("s.start_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build available slots query: %w", err)
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query available slots: %w", err)
	}
	defer rows.Close()

	var slots []*domain.Slot
	for rows.Next() {
		sl := &domain.Slot{}
		if err := rows.Scan(&sl.ID, &sl.RoomID, &sl.Start, &sl.End); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		slots = append(slots, sl)
	}
	return slots, rows.Err()
}

func (r *SlotRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Slot, error) {
	sql, args, err := psql.
		Select("id", "room_id", "start_at", "end_at").
		From("slots").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get slot query: %w", err)
	}

	sl := &domain.Slot{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&sl.ID, &sl.RoomID, &sl.Start, &sl.End)
	if err != nil {
		return nil, fmt.Errorf("query slot by id: %w", err)
	}
	return sl, nil
}
