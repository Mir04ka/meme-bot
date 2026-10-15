package scheduler

import (
	"context"
	"log"
	"math/rand"
	"meme-bot/internal/tgbot"
	"time"
)

type Slot struct {
	Start time.Time
	End   time.Time
}

func Start(ctx context.Context, job func(ctx context.Context) error, tb *tgbot.TelegramBot) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	log.Println("Starting scheduler: 4 memes/day between 09:10 and 23:50 (UTC+3)...")

	go runLoop(ctx, loc, job, tb)
}

func getDaySlots(date time.Time, loc *time.Location) []Slot {
	year, month, day := date.Date()

	s1 := time.Date(year, month, day, 9, 10, 0, 0, loc)
	e1 := time.Date(year, month, day, 12, 50, 0, 0, loc)

	s2 := e1
	e2 := time.Date(year, month, day, 16, 30, 0, 0, loc)

	s3 := e2
	e3 := time.Date(year, month, day, 20, 10, 0, 0, loc)

	s4 := e3
	e4 := time.Date(year, month, day, 23, 50, 0, 0, loc)

	return []Slot{
		{Start: s1, End: e1},
		{Start: s2, End: e2},
		{Start: s3, End: e3},
		{Start: s4, End: e4},
	}
}

func getEligiblePostTimes(day time.Time, minTime time.Time, loc *time.Location, r *rand.Rand) []time.Time {
	slots := getDaySlots(day, loc)
	var times []time.Time

	for _, slot := range slots {
		if slot.Start.After(minTime) {
			slotLen := slot.End.Sub(slot.Start)
			offset := time.Duration(r.Int63n(int64(slotLen)))
			postTime := slot.Start.Add(offset)
			times = append(times, postTime)
		}
	}

	return times
}

func runLoop(ctx context.Context, loc *time.Location, job func(context.Context) error, tb *tgbot.TelegramBot) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	now := time.Now().In(loc)
	targetDay := now

	queue := getEligiblePostTimes(targetDay, now, loc, r)

	for len(queue) == 0 {
		targetDay = targetDay.AddDate(0, 0, 1)
		dayStart := time.Date(targetDay.Year(), targetDay.Month(), targetDay.Day(), 0, 0, 0, 0, loc)
		queue = append(queue, getEligiblePostTimes(targetDay, dayStart, loc, r)...)
	}

	for {
		if len(queue) == 0 {
			targetDay = targetDay.AddDate(0, 0, 1)
			dayStart := time.Date(targetDay.Year(), targetDay.Month(), targetDay.Day(), 0, 0, 0, 0, loc)
			queue = append(queue, getEligiblePostTimes(targetDay, dayStart, loc, r)...)
			if len(queue) == 0 {
				continue
			}
		}

		nextPost := queue[0]
		queue = queue[1:]

		log.Printf("[Scheduler] Next meme scheduled at: %s", nextPost.Format("2006-01-02 15:04:05 MST"))

		wait := time.Until(nextPost)
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				log.Println("[Scheduler] Stopped by context")
				return
			case <-timer.C:
			}
		}

		log.Printf("[Scheduler] Executing scheduled post at %s", time.Now().In(loc).Format("2006-01-02 15:04:05 MST"))
		if err := job(ctx); err != nil {
			log.Printf("[Scheduler] Job error: %s", err)
		}
	}
}
