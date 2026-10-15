package tgbot

import (
	"context"
	"log"
	"meme-bot/internal/config"
	"meme-bot/internal/repository"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type TelegramBot struct {
	ctx  context.Context
	bot  *bot.Bot
	repo *repository.MemeRepositoryImpl
}

var cfg config.BotConfig

func New(ctx context.Context, c config.BotConfig, repo *repository.MemeRepositoryImpl) *TelegramBot {
	cfg = c

	tb := &TelegramBot{
		ctx:  ctx,
		repo: repo,
	}

	opts := []bot.Option{
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {
			tb.handler(ctx, b, update)
		}),
		bot.WithCallbackQueryDataHandler("setPrioritized_", bot.MatchTypePrefix, tb.setPrioritizedHandler),
		bot.WithCallbackQueryDataHandler("setUnprioritized_", bot.MatchTypePrefix, tb.setPrioritizedHandler),
		bot.WithCallbackQueryDataHandler("page_", bot.MatchTypePrefix, tb.pageCallbackHandler),
		bot.WithCallbackQueryDataHandler("noop", bot.MatchTypeExact, tb.noopCallbackHandler),
	}

	b, err := bot.New(
		cfg.Token,
		opts...,
	)
	if err != nil {
		log.Fatalf("bot.New error: %s", err)
	}

	tb.bot = b

	b.RegisterHandler(bot.HandlerTypeMessageText, "/group", bot.MatchTypeExact, tb.groupHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/close", bot.MatchTypeExact, tb.closeGroupHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/memes", bot.MatchTypeExact, tb.showMemesHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/left", bot.MatchTypeExact, tb.showMemesLeftCountHandler)

	log.Println("Running bot...")
	go b.Start(ctx)

	return tb
}
