package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/internal/domain"
)

type RoomRepository struct {
	db *pgxpool.Pool
}

func NewRoomRepository(db *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, name string, description *string, capacity *int) (*domain.Room, error) {
	sql, args, err := psql.
		Insert("rooms").
		Columns("name", "description", "capacity").
		Values(name, description, capacity).
		Suffix("RETURNING id, name, description, capacity, created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build insert room query: %w", err)
	}

	room := &domain.Room{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert room: %w", err)
	}
	return room, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]*domain.Room, error) {
	sql, args, err := psql.
		Select("id", "name", "description", "capacity", "created_at").
		From("rooms").
		OrderBy("created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list rooms query: %w", err)
	}

	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	var rooms []*domain.Room
	for rows.Next() {
		room := &domain.Room{}
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		rooms = append(rooms, room)
	}
	return rooms, rows.Err()
}

func (r *RoomRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Room, error) {
	sql, args, err := psql.
		Select("id", "name", "description", "capacity", "created_at").
		From("rooms").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get room query: %w", err)
	}

	room := &domain.Room{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("query room by id: %w", err)
	}
	return room, nil
}
