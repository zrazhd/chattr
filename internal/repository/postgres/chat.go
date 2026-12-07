package postgres

import (
	"context"
	"fmt"

	"chattr/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepo struct {
	pool *pgxpool.Pool
}

func NewChatRepo(pool *pgxpool.Pool) *ChatRepo {
	return &ChatRepo{pool: pool}
}

func (repo *ChatRepo) CreateChat(ctx context.Context, chat *domain.Chat) error {
	sql := `INSERT INTO chats(ID, Name, IsGroup, CreatedAt)
	VALUES ($1, $2, $3, $4)`

	_, err := repo.pool.Exec(ctx, sql, chat.ID, chat.Name, chat.IsGroup, chat.CreatedAt)
	if err != nil {
		return fmt.Errorf("cannot create chat: %w", err)
	}

	return nil
}

func (repo *ChatRepo) DeleteChat(ctx context.Context, id string) error {
	sql := `DELETE FROM chats WHERE ID = $1`

	_, err := repo.pool.Exec(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("cannot delete chat with id %s: %w", id, err)
	}
	return nil
}
