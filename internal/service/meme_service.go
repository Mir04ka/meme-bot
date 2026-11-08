package service

import (
	"context"
	"errors"
	"fmt"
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
		log.Println("GetCurrentMemeAndMarkAsPosted error: %s", err)
		_ = s.sender.SendError(fmt.Sprintf("Get meme from DB error: %s", err.Error()))
		return err
	}

	if meme == nil {
		log.Println("meme not found in repository")
		_ = s.sender.SendError("No memes left!")
		return errors.New("no memes to post")
	}

	if err := s.sender.PostMeme(meme); err != nil {
		log.Printf("Failed to post meme ID %d: %s", meme.ID, err)
		_ = s.sender.SendError(fmt.Sprintf("Failed to publish the meme (ID: %d): %s", meme.ID, err.Error()))
		return err
	}

	return nil
}
