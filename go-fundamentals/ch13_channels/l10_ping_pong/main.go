package main

import (
	"fmt"
	"time"
)

// pingPong coordinates two background goroutines (pinger and ponger) using two
// unbuffered channels to pass signals back and forth synchronously.
func pingPong(numPings int) {
	// Create two unbuffered signaling channels.
	// chan struct{} uses 0 bytes of memory—perfect when only the timing/event matters.
	pings := make(chan struct{})
	pongs := make(chan struct{})

	// Launch ponger and pinger concurrently in separate goroutines.
	// Both will block on channel operations until the other side is ready.
	go ponger(pings, pongs)
	go pinger(pings, numPings)

	// Run the final receiver synchronously on the main goroutine (NO "go" keyword).
	// Because unbuffered receives block, this keeps pingPong() alive until
	// ponger closes the "pongs" channel—preventing early program exit.
	func() {
		i := 0
		// "for range pongs" continuously reads from pongs until close(pongs) is called.
		for range pongs {
			fmt.Println("got pong", i)
			i++
		}
		fmt.Println("pongs done")
	}()
}

// don't touch below this line

// pinger sends numPings signals into the pings channel with exponential backoff,
// then closes pings so ponger knows no more pings are coming.
func pinger(pings chan struct{}, numPings int) {
	sleepTime := 50 * time.Millisecond
	for i := 0; i < numPings; i++ {
		fmt.Printf("sending ping %v\n", i)
		pings <- struct{}{} // Blocks until ponger receives from pings
		time.Sleep(sleepTime)
		sleepTime *= 2
	}
	// Only the sender should close a channel. This terminates ponger's "for range pings".
	close(pings)
}

// ponger listens for each ping, immediately replies on pongs, and closes pongs
// once the pings channel is closed and drained.
func ponger(pings, pongs chan struct{}) {
	i := 0
	for range pings { // Blocks waiting for each ping; exits cleanly when pings is closed
		fmt.Printf("got ping %v, sending pong %v\n", i, i)
		pongs <- struct{}{} // Blocks until pingPong's receiver loop reads from pongs
		i++
	}
	fmt.Println("pings done")
	// Signal to pingPong's receiver loop that all pongs have been sent.
	close(pongs)
}

func test(numPings int) {
	fmt.Println("Starting game...")
	pingPong(numPings)
	fmt.Println("===== Game over =====")
}

func main() {
	test(4)
	test(3)
	test(2)
}
