package database

import (
	"log"
	"os"
	"strconv"
)

const fileName string = "last_post_time.txt"

func SaveLastTimestamp(timestamp int64) error {
	err := os.WriteFile(fileName, []byte(strconv.FormatInt(timestamp, 10)), 0644)
	if err != nil {
		return err
	}
	log.Println("Saved last post time")
	return nil
}

func MustGetLastTimestamp(rollbackValue int64) int64 {
	file, err := os.ReadFile("input.txt")
	if err != nil || len(file) == 0 {
		return rollbackValue
	}
	ts, err := strconv.ParseInt(string(file), 10, 64)
	if err != nil {
		return rollbackValue
	}
	log.Println("Loaded last post time")
	return ts
}
