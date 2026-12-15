package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"chattr/internal/domain"

	"github.com/google/uuid"
)

type MessageUsecase struct {
	repo     domain.MessageRepo
	chatRepo domain.ChatRepo
}

func NewMessageUsecase(repo domain.MessageRepo, chatRepo domain.ChatRepo) *MessageUsecase {
	return &MessageUsecase{repo: repo}
}

func (u *MessageUsecase) SendMessage(ctx context.Context, senderID, chatID, content string) (*domain.Message, error) {
	isMember, err := u.chatRepo.IsMember(ctx, chatID, senderID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, errors.New("Sender is not a member")
	}
	message := &domain.Message{
		ID:        uuid.NewString(),
		ChatID:    chatID,
		SenderID:  senderID,
		Content:   content,
		CreatedAt: time.Now(),
	}
	if err := message.Validate(); err != nil {
		return nil, fmt.Errorf("wrong message: %w", err)
	}

	err = u.repo.SaveMessage(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("cannot save message in the db: %w", err)
	}

	return message, nil
}

func (u *MessageUsecase) DeleteMessage(ctx context.Context, senderID, chatID, messageID string) error {
	isMember, err := u.chatRepo.IsMember(ctx, chatID, senderID)
	if err != nil {
		return err
	}
	if !isMember {
		return fmt.Errorf("user is not a member of this chat: %w", err)
	}
	isHisMessage, err := u.repo.IsHisMessage(ctx, messageID, senderID)
	if err != nil {
		return err
	}
	if !isHisMessage {
		return fmt.Errorf("you cannot not yours message: %w", err)
	}
	err = u.repo.DeleteMessage(ctx, messageID)
	if err != nil {
		return fmt.Errorf("cannot delete message: %w", err)
	}

	return nil
}
