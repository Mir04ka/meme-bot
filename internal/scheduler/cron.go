package scheduler

import (
	"context"
	"log"
	"meme-bot/internal/tgbot"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

func Start(ctx context.Context, job func(context.Context) error, tb *tgbot.TelegramBot) *cron.Cron {
	loc := time.FixedZone("UTC+3", 3*60*60)
	c := cron.New(cron.WithLocation(loc))

	times := []string{
		"09:00", "10:20", "11:40",
		"13:00", "14:20", "15:40",
		"17:00", "18:20", "19:40",
		"21:00", "22:20", "23:40",
	}

	log.Print("Starting scheduler...")

	for _, t := range times {
		t := t

		spec := toCronSpec(t)

		_, err := c.AddFunc(spec, func() {
			log.Println("Scheduled job running at", spec)

			if err := job(ctx); err != nil {
				log.Println("job failed:", err)
				_ = tb.SendError(err.Error())
			}
		})
		if err != nil {
			log.Fatal("Failed to schedule cron job:", err)
		}
	}

	c.Start()

	go func() {
		<-ctx.Done()
		log.Println("Shutting down scheduler")
		c.Stop()
	}()

	return c
}

func toCronSpec(t string) string {
	parts := strings.Split(t, ":")
	if len(parts) != 2 {
		log.Fatalf("invalid time format: %s", t)
	}
	return parts[1] + " " + parts[0] + " * * *"
}
