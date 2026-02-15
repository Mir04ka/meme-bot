package database

import (
	"math/rand/v2"
	"time"
)

const (
	minDelay       = 3600  // 1 hour
	maxDelay       = 10800 // 3 hours
	minDayPostTime = 36001 // 10:00+1sec
	maxDayPostTime = 86399 // 24:00-1sec
)

var lastPostTime int64 = 0

func randInt64(min, max int64) int64 {
	return min + rand.Int64N(max-min+1)
}

func clampInt(value, min, max int64) int64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func timestampToDateAndTime(timestamp int64) (time.Time, time.Time) {
	var now = time.Unix(timestamp, 0)
	var date = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	var tm = time.Date(0, 0, 0, now.Hour(), now.Minute(), now.Second(), 0, loc)
	return date, tm
}

//func GetNearestPostingTime() time.Time {
//	var today time.Time = time.Date(time.Now().In(loc).Year(), time.Now().In(loc).Month(), time.Now().In(loc).Day(), 0, 0, 0, 0, loc)
//	var timeToday time.Time = time.Date(0, 0, 0, time.Now().In(loc).Hour(), time.Now().In(loc).Minute(), time.Now().In(loc).Second(), 0, loc)
//
//	for _, t := range timesToPost {
//		if t > int64(timeToday.Hour()*3600+timeToday.Minute()*60+timeToday.Second())+timeJitter*2+10 {
//			return today.Add(time.Duration(t) * time.Second).Add(time.Duration(randRange(-timeJitter, timeJitter)) * time.Second)
//		}
//	}
//
//	return today.AddDate(0, 0, 1).Add(time.Duration(timesToPost[0]) * time.Second).Add(time.Duration(randRange(-timeJitter, timeJitter)) * time.Second)
//}

func MemeJustSent() error {
	lastPostTime = time.Now().In(loc).Unix()
	return SaveLastTimestamp(lastPostTime)
}

func GetNextPosingTime() time.Time {
	var todayDate = time.Date(time.Now().In(loc).Year(), time.Now().In(loc).Month(), time.Now().In(loc).Day(), 0, 0, 0, 0, loc).Unix()

	if lastPostTime == 0 {
		t := MustGetLastTimestamp(0)
		if t == 0 {
			return time.Unix(clampInt(time.Now().In(loc).Unix(), todayDate+minDayPostTime, todayDate+maxDayPostTime), 0)
		}
		lastPostTime = t
	}

	dt, tm := timestampToDateAndTime(lastPostTime)
	if tm.Unix()+minDelay < maxDayPostTime {
		return time.Unix(clampInt(dt.Unix()+randInt64(tm.Unix()+minDelay, tm.Unix()+maxDelay), dt.Unix()+minDayPostTime, dt.Unix()+maxDayPostTime), 0)
	}
	return dt.AddDate(0, 0, 1).Add(time.Duration(randInt64(minDayPostTime, minDayPostTime+maxDelay)) * time.Second)
}
