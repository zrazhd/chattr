package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatMembersRepo struct {
	pool *pgxpool.Pool
}

func NewChatMembersRepo(pool *pgxpool.Pool) *ChatMembersRepo {
	return &ChatMembersRepo{pool: pool}
}

func (repo *ChatMembersRepo) AddUser(ctx context.Context, chatID, userID, role string) error {
	sql := `INSERT INTO chat_members(chat_id, user_id, role, joined_at) VALUES($1, $2, $3, $4)`
	_, err := repo.pool.Exec(ctx, sql, chatID, userID, role, time.Now())
	if err != nil {
		return fmt.Errorf("error inserting chat member: %w", err)
	}
	return nil
}

func (repo *ChatMembersRepo) GetRole(ctx context.Context, userID string) (string, error) {
	sql := `SELECT role FROM chat_members WHERE user_id = $1`

	var role string
	err := repo.pool.QueryRow(ctx, sql, userID).Scan(&role)
	if err != nil {
		return "", fmt.Errorf("cannot get role of the user: %w", err)
	}

	return role, nil
}
