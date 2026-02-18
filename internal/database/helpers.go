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

func GetNextPosingTime() time.Time {
	now := time.Now().In(loc)

	dt := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	secondsToday := int64(now.Hour()*3600 + now.Minute()*60 + now.Second())

	for i, t := range timeKeys {
		if secondsToday < t {
			return dt.Add(time.Duration(randInt64(timeKeys[i], timeKeys[i]+maxInterval)) * time.Second)
		}
	}

	return dt.AddDate(0, 0, 1).Add(time.Duration(randInt64(timeKeys[0], timeKeys[0]+maxInterval)) * time.Second)
}
