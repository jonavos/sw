package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

func main() {
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sw: stdin is not a terminal:", err)
		os.Exit(1)
	}
	restore := func() { term.Restore(fd, oldState) }
	defer restore()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	keys := make(chan byte, 8)
	go func() {
		buf := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || n == 0 {
				return
			}
			keys <- buf[0]
		}
	}()

	start := time.Now()
	lap := 1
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

	quit := func() {
		print(time.Since(start))
		fmt.Print("\r\n")
		restore()
		os.Exit(0)
	}

	print(0)
	for {
		select {
		case <-ticker.C:
			print(time.Since(start))
		case k := <-keys:
			switch k {
			case 0x03, 'q', 'Q':
				quit()
			case ' ':
				print(time.Since(start))
				fmt.Printf(" [%d]\r\n", lap)
				lap++
			}
		case <-sigs:
			quit()
		}
	}
}
