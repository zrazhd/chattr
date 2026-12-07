package postgres

import (
	"context"
	"fmt"

	"chattr/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepo struct {
	pool *pgxpool.Pool
}

func NewMessageRepo(pool *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{pool: pool}
}

func (repo *MessageRepo) SaveMessage(ctx context.Context, mes *domain.Message) error {
	sql := `INSERT INTO messages(ID, ChatID, SenderID, Content, CreatedAt)
	VALUES ($1, $2, $3, $4, $5)`

	_, err := repo.pool.Exec(ctx, sql, mes.ID, mes.ChatID, mes.SenderID, mes.Content, mes.CreatedAt)
	if err != nil {
		return fmt.Errorf("cannot save message: %w", err)
	}
	return nil
}

func (repo *MessageRepo) DeleteMessage(ctx context.Context, id string) error {
	sql := `DELETE FROM messages WHERE ID = $1`

	_, err := repo.pool.Exec(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("cannot delete message with id %s: %w", id, err)
	}
	return nil
}
