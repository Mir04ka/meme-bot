package database

import (
	"math/rand/v2"
	"time"
)

var timesToPost = []int64{29400, 33240, 37080, 40920, 44760, 48600, 52440, 56280, 59640, 63000, 66360, 69720, 73080, 76440, 79800, 83160, 85860}

const timeJitter = 300

func randRange(min, max int) int {
	return rand.IntN(max-min) + min
}

func GetNearestPostingTime() time.Time {
	var today time.Time = time.Date(time.Now().In(loc).Year(), time.Now().In(loc).Month(), time.Now().In(loc).Day(), 0, 0, 0, 0, loc)
	var timeToday time.Time = time.Date(0, 0, 0, time.Now().In(loc).Hour(), time.Now().In(loc).Minute(), time.Now().In(loc).Second(), 0, loc)

	for _, t := range timesToPost {
		if t > int64(timeToday.Hour()*3600+timeToday.Minute()*60+timeToday.Second())+timeJitter*2+10 {
			return today.Add(time.Duration(t) * time.Second).Add(time.Duration(randRange(-timeJitter, timeJitter)) * time.Second)
		}
	}

	return today.AddDate(0, 0, 1).Add(time.Duration(timesToPost[0]) * time.Second).Add(time.Duration(randRange(-timeJitter, timeJitter)) * time.Second)
}
