package main

import (
	"context"
	"log"
	"meme-bot/internal/database"
	"meme-bot/internal/scheduler"
	"meme-bot/internal/telegram"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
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
	database.Init()
	err = database.NewDB(ctx, os.Getenv("DB_STRING"))
	if err != nil {
		log.Fatalf("database.NewDB error: %s", err)
	}

	telegram.Init(ctx, botToken, adminID, channelID)

	go scheduler.Scheduler(ctx, timerTriggered)

	telegram.Run(ctx)
}

func timerTriggered(ctx context.Context) error {
	fileIDs, isPhoto, err := database.GetCurrentMemeAndMarkAsPosted(ctx)
	if err != nil {
		log.Printf("GetCurrentMemeAndMarkAsPosted error: %s", err)
		telegram.SendToAdmin(err.Error())
	}

	telegram.SendMeme(fileIDs, isPhoto)

	if err != nil {
		telegram.SendToAdmin(err.Error())
	}

	nextMemeTime := database.GetNextPosingTime()
	log.Printf("NextMemeTime: %s", nextMemeTime)

	delay := time.Until(nextMemeTime)
	if delay < 0 {
		delay = time.Second
	}

	return nil
}
