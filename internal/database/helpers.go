package database

import (
	"math/rand/v2"
	"time"
)

var timeKeys = []int64{36000, 43200, 50400, 54000, 61200, 68400, 75600} // 10, 12, 14, 16, 18, 20, 22
const maxInterval = 7000                                                // 2 hours - 200 sec

func randInt64(min, max int64) int64 {
	return min + rand.Int64N(max-min+1)
}

func timestampToDateAndTime(timestamp int64) (time.Time, time.Time) {
	var now = time.Unix(timestamp, 0)
	var date = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	var tm = time.Date(0, 0, 0, now.Hour(), now.Minute(), now.Second(), 0, loc)
	return date, tm
}

func GetNextPosingTime() time.Time {
	dt, tm := timestampToDateAndTime(time.Now().In(loc).Unix())

	for i, t := range timeKeys {
		if tm.Unix() < t {
			if i == len(timeKeys)-1 {
				return dt.AddDate(0, 0, 1).Add(time.Duration(randInt64(timeKeys[0], timeKeys[0]+maxInterval)))
			}
			return dt.Add(time.Duration(randInt64(timeKeys[i], timeKeys[i]+maxInterval)))
		}
	}

	return time.Now().In(loc)
}
