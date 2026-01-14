package scheduler

import (
	"context"
	"log"
	"meme-bot/internal/database"
	"time"
)

func Scheduler(ctx context.Context, job func(context.Context) error) {
	for {
		nextTime := database.GetNearestPostingTime()
		log.Printf("Scheduling next posting time: %v", nextTime)

		delay := time.Until(nextTime)
		if delay < 0 {
			delay = time.Second
		}

		select {
		case <-time.After(delay):
			if err := job(ctx); err != nil {
				log.Println(err)
			}
		case <-ctx.Done():
			return
		}
	}
}
