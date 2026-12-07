// Package postgres something
package postgres

import (
	"context"
	"fmt"

	"chattr/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (repo *UserRepo) SaveUser(ctx context.Context, u *domain.User) error {
	sql := `INSERT INTO users(ID, Username, Password, CreatedAt)
	VALUES($1, $2, $3, $4)`

	_, err := repo.pool.Exec(ctx, sql, u.ID, u.Username, u.Password, u.CreatedAt)
	if err != nil {
		return fmt.Errorf("cannot save user: %w", err)
	}
	return nil
}

func (repo *UserRepo) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	sql := `SELECT ID, Username, Password, CreatedAt FROM users WHERE ID = $1`

	var user domain.User

	err := repo.pool.QueryRow(ctx, sql, id).Scan(user.ID, user.Username, user.Password, user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("cannot get user with id %s: %w", id, err)
	}
	return &user, nil
}

func (repo *UserRepo) DeleteUser(ctx context.Context, id string) error {
	sql := `DELETE FROM users WHERE ID = $1`

	_, err := repo.pool.Exec(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("cannot delete user with id %s: %w", id, err)
	}
	return nil
}
