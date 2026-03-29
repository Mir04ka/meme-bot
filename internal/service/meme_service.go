package service

import (
	"context"
	"errors"
	"log"
	"meme-bot/internal/repository"
	"meme-bot/internal/tgbot"
)

type MemeService struct {
	repo   repository.MemeRepository
	sender *tgbot.TelegramBot
}

func New(mr repository.MemeRepository, sender *tgbot.TelegramBot) *MemeService {
	return &MemeService{
		repo:   mr,
		sender: sender,
	}
}

func (s *MemeService) PostNextMeme(ctx context.Context) error {
	meme, err := s.repo.GetNextMemeAndMarkAsPosted(ctx)
	if err != nil {
		log.Printf("GetCurrentMemeAndMarkAsPosted error: %s", err)
		_ = s.sender.SendError(err.Error())
		return err
	}

	if meme == nil {
		log.Printf("meme not found in repository")
		return errors.New("meme not found in repository")
	}

	if err := s.sender.PostMeme(meme); err != nil {
		log.Println("send error:", err)
		return err
	}

	return nil
}
