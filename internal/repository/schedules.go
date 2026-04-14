package repository

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/internal/domain"
)

var scheduleColumns = []string{
	"id",
	"room_id",
	"days_of_week",
	"to_char(start_time, 'HH24:MI')",
	"to_char(end_time, 'HH24:MI')",
}

type ScheduleRepository struct {
	db *pgxpool.Pool
}

func NewScheduleRepository(db *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID uuid.UUID) (*domain.Schedule, error) {
	sql, args, err := psql.
		Select(scheduleColumns...).
		From("schedules").
		Where(sq.Eq{"room_id": roomID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get schedule query: %w", err)
	}

	sch := &domain.Schedule{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&sch.ID, &sch.RoomID, &sch.DaysOfWeek, &sch.StartTime, &sch.EndTime)
	if err != nil {
		return nil, fmt.Errorf("query schedule: %w", err)
	}
	return sch, nil
}

func (r *ScheduleRepository) CreateWithSlots(
	ctx context.Context,
	roomID uuid.UUID,
	daysOfWeek []int,
	startTime, endTime string,
	slots []domain.SlotInput,
) (*domain.Schedule, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	insertSQL, insertArgs, err := psql.
		Insert("schedules").
		Columns("room_id", "days_of_week", "start_time", "end_time").
		Values(roomID, daysOfWeek, sq.Expr("?::time", startTime), sq.Expr("?::time", endTime)).
		Suffix("RETURNING id, room_id, days_of_week, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build insert schedule query: %w", err)
	}

	sch := &domain.Schedule{}
	err = tx.QueryRow(ctx, insertSQL, insertArgs...).
		Scan(&sch.ID, &sch.RoomID, &sch.DaysOfWeek, &sch.StartTime, &sch.EndTime)
	if err != nil {
		return nil, fmt.Errorf("insert schedule: %w", err)
	}

	if err = bulkInsertSlots(ctx, tx, roomID, slots); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return sch, nil
}

func (r *ScheduleRepository) ListAll(ctx context.Context) ([]*domain.Schedule, error) {
	sql, args, err := psql.
		Select(scheduleColumns...).
		From("schedules").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list schedules query: %w", err)
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query all schedules: %w", err)
	}
	defer rows.Close()

	var out []*domain.Schedule
	for rows.Next() {
		sch := &domain.Schedule{}
		if err := rows.Scan(&sch.ID, &sch.RoomID, &sch.DaysOfWeek, &sch.StartTime, &sch.EndTime); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		out = append(out, sch)
	}
	return out, rows.Err()
}

func (r *ScheduleRepository) BulkInsertFutureSlots(ctx context.Context, roomID uuid.UUID, slots []domain.SlotInput) error {
	if len(slots) == 0 {
		return nil
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err = bulkInsertSlots(ctx, tx, roomID, slots); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *ScheduleRepository) GetMaxSlotStart(ctx context.Context, roomID uuid.UUID) (*time.Time, error) {
	sql, args, err := psql.
		Select("MAX(start_at)").
		From("slots").
		Where(sq.Eq{"room_id": roomID}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build max slot query: %w", err)
	}

	var t *time.Time
	err = r.db.QueryRow(ctx, sql, args...).Scan(&t)
	return t, err
}

func bulkInsertSlots(ctx context.Context, tx pgx.Tx, roomID uuid.UUID, slots []domain.SlotInput) error {
	q := psql.
		Insert("slots").
		Columns("room_id", "start_at", "end_at").
		Suffix("ON CONFLICT (room_id, start_at) DO NOTHING")

	for _, s := range slots {
		q = q.Values(roomID, s.Start, s.End)
	}

	sql, args, err := q.ToSql()
	if err != nil {
		return fmt.Errorf("build bulk insert slots query: %w", err)
	}
	if _, err = tx.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("bulk insert slots: %w", err)
	}
	return nil
}
