package mysql

import (
	"context"
	"database/sql"

	"taskforge/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return UserRepository{db: db}
}

func (r UserRepository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO users (email, password_hash, name)
		VALUES (?, ?, ?)`,
		user.Email, user.PasswordHash, user.Name,
	)
	if err != nil {
		return domain.User{}, normalizeWriteError(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return domain.User{}, err
	}
	return r.FindByID(ctx, id)
}

func (r UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.scanOne(ctx, `SELECT id, email, password_hash, name, created_at FROM users WHERE email = ?`, email)
}

func (r UserRepository) FindByID(ctx context.Context, id int64) (domain.User, error) {
	return r.scanOne(ctx, `SELECT id, email, password_hash, name, created_at FROM users WHERE id = ?`, id)
}

func (r UserRepository) scanOne(ctx context.Context, query string, args ...any) (domain.User, error) {
	var user domain.User
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.CreatedAt,
	)
	return user, mapError(err)
}
