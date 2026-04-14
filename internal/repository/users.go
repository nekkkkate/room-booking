package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking/internal/domain"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash string, role domain.Role) (*domain.User, error) {
	sql, args, err := psql.
		Insert("users").
		Columns("email", "password_hash", "role").
		Values(email, passwordHash, role).
		Suffix("RETURNING id, email, role, created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build insert user query: %w", err)
	}

	u := &domain.User{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}
	return u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	sql, args, err := psql.
		Select("id", "email", "password_hash", "role", "created_at").
		From("users").
		Where(sq.Eq{"email": email}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build get user query: %w", err)
	}

	u := &domain.User{}
	var hash *string
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&u.ID, &u.Email, &hash, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("query user by email: %w", err)
	}
	u.PasswordHash = hash
	return u, nil
}

func (r *UserRepository) EnsureDummyUser(ctx context.Context, id uuid.UUID, email string, role domain.Role) (*domain.User, error) {
	sql, args, err := psql.
		Insert("users").
		Columns("id", "email", "role").
		Values(id, email, role).
		Suffix("ON CONFLICT (id) DO UPDATE SET email = EXCLUDED.email RETURNING id, email, role, created_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build ensure dummy user query: %w", err)
	}

	u := &domain.User{}
	err = r.db.QueryRow(ctx, sql, args...).
		Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("ensure dummy user: %w", err)
	}
	return u, nil
}
