package main

import "time"

func Schedule(duration time.Duration, callback func()) {
	ticker := time.NewTicker(duration)
	for {
		select {
		case <-ticker.C:
			callback()
		}
	}
}
