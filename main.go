package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	start := time.Now()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	print := func(d time.Duration) {
		ms := d.Milliseconds()
		h := ms / 3600000
		m := (ms / 60000) % 60
		s := (ms / 1000) % 60
		frac := ms % 1000
		switch {
		case h > 0:
			fmt.Printf("\r%d:%02d:%02d.%03d", h, m, s, frac)
		case m > 0:
			fmt.Printf("\r%d:%02d.%03d", m, s, frac)
		default:
			fmt.Printf("\r%d.%03d", s, frac)
		}
	}

	print(0)
	for {
		select {
		case <-ticker.C:
			print(time.Since(start))
		case <-sigs:
			print(time.Since(start))
			fmt.Println()
			return
		}
	}
}
