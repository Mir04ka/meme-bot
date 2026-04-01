package repository

import (
	"context"
	"meme-bot/internal/domain"
)

type MemeRepository interface {
	Add(ctx context.Context, meme domain.Meme) error
	GetNextMemeAndMarkAsPosted(ctx context.Context) (*domain.Meme, error)
	GetNotPostedMemes(ctx context.Context, offset int, sortDesc bool) ([]domain.Meme, error)
	GetNotPostedMemesCount(ctx context.Context) (int, error)
	SetPrioritized(ctx context.Context, meme domain.Meme) error
}
