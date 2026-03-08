package main

import (
	"fmt"
	"time"
)

func sleep(duration time.Duration) {
	done := make(chan bool)
	go func() {
		timer := time.NewTimer(duration)
		<-timer.C
		done <- true
	}()
}

func main() {
	fmt.Println("Start:", time.Now())

	sleep(2 * time.Second)

	fmt.Println("End:", time.Now())
}
