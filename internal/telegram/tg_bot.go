package telegram

import (
	"context"
	"log"

	"github.com/go-telegram/bot"
)

type MemeBot struct {
	ctx context.Context
	bot *bot.Bot
}

type Config struct {
	Token     string
	AdminID   int64
	ChannelID int64
}

var mb MemeBot
var cfg Config

func Init(ctx context.Context, token string, adminID int64, channelID int64) {
	cfg.Token = token
	cfg.AdminID = adminID
	cfg.ChannelID = channelID

	b, err := bot.New(token, bot.WithDefaultHandler(handler))
	if err != nil {
		log.Fatalf("bot.New error: %s", err)
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "/group", bot.MatchTypeExact, groupHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/close", bot.MatchTypeExact, closeGroupHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/memes", bot.MatchTypeExact, showMemesHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/left", bot.MatchTypeExact, showMemesLeftCountHandler)

	mb = MemeBot{
		ctx: ctx,
		bot: b,
	}

	log.Println("Bot initialized")
}

func Run(ctx context.Context) {
	log.Printf("Bot is now running")
	mb.bot.Start(ctx)
}
