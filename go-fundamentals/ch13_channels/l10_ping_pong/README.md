# Go Channels — Study Notes (CH13: Ping Pong)

## 1. What Are Channels?
A **channel** (`chan`) is a typed, thread-safe pipe that lets concurrent **goroutines** send and receive values safely without manual locks or shared-memory race conditions.

* **Blocking by default (Unbuffered):** Sending (`ch <- val`) pauses the sender until another goroutine receives (`<-ch`), and receiving pauses the receiver until a value is sent. This creates automatic synchronization between goroutines.
* **Empty struct signaling (`chan struct{}`):** Uses `0` bytes of memory. Ideal when you only care about *when* an event happens (a signal) rather than passing actual data.

## 2. How to Build & Use Channels
1. **Create a channel** with `make`:
   * Unbuffered (synchronous handoff): `pings := make(chan struct{})`
   * Buffered (holds up to 5 items before blocking): `buffered := make(chan int, 5)`
2. **Send a value** into the channel: `pings <- struct{}{}`
3. **Receive a value** from the channel: `msg := <-pings` (or loop until closed with `for range pings { ... }`)
4. **Close the channel** from the **sender** side when done: `close(pings)`
   * Closing unblocks any `for range` loops listening on that channel.
   * Never close a channel from the receiver side or send to a closed channel—both cause a runtime panic.

## 3. How Channels Help
* **Safe Concurrency ("Share memory by communicating"):** Eliminates data races without needing `sync.Mutex` locks.
* **Built-in Synchronization:** In `pingPong`, `pinger` and `ponger` move in lockstep—`ponger` waits for each ping, and `main` blocks on `for range pongs` until all rounds finish.
* **Clean Lifecycle Shutdown:** Closing `pings` cascades cleanly into closing `pongs`, signaling the main goroutine that all background work is finished.
