package main

import (
	"context"
	"log"
	"meme-bot/internal/config"
	"meme-bot/internal/database"
	"meme-bot/internal/repository"
	"meme-bot/internal/scheduler"
	"meme-bot/internal/service"
	"meme-bot/internal/tgbot"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	botToken := os.Getenv("BOT_TOKEN")
	adminIDstr := os.Getenv("ADMIN_ID")
	channelIDstr := os.Getenv("CHANNEL_ID")

	if botToken == "" || adminIDstr == "" || channelIDstr == "" {
		log.Fatal("Bot token, admin token, channel id should be set.")
	}

	adminID, err := strconv.ParseInt(adminIDstr, 10, 64)
	if err != nil {
		log.Fatal("Invalid admin ID")
	}
	channelID, err := strconv.ParseInt(channelIDstr, 10, 64)
	if err != nil {
		log.Fatal("Invalid channel ID")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Println("Initializing DB...")
	var pool *pgxpool.Pool
	pool, err = database.New(ctx, os.Getenv("DB_STRING"))
	if err != nil {
		log.Fatalf("database.NewDB error: %s", err)
	}

	memeRepo := repository.NewMemeRepositoryImpl(pool)
	telegramBot := tgbot.New(
		ctx,
		config.BotConfig{
			Token:     botToken,
			AdminID:   adminID,
			ChannelID: channelID,
		},
		memeRepo,
	)
	memeService := service.New(memeRepo, telegramBot)
	scheduler.Start(ctx, memeService.PostNextMeme, telegramBot)

	<-ctx.Done()
	log.Println("Shutting down...")
}
