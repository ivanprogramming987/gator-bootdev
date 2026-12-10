package main

import (
	"fmt"
	"time"
)

func aggregate(s *state, time_between_reqs string) error {
	fmt.Printf("Collecting feeds every %s\n", time_between_reqs)

	timeBetweenReqs, err := time.ParseDuration(time_between_reqs)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(timeBetweenReqs)
	for ;; <-ticker.C {
		scrapeFeeds(s)
	}
}
