package scheduler

import (
	"context"
	"log"
	"meme-bot/internal/database"
	"time"
)

func Scheduler(ctx context.Context, job func(context.Context) error) {
	nextTime := database.GetNextPosingTime()
	log.Printf("Scheduling next posting time: %v", nextTime)
	timer := time.NewTimer(time.Duration(nextTime.Unix()) * time.Second)

	<-timer.C
	if err := job(ctx); err != nil {
		log.Println(err)
	}
}
