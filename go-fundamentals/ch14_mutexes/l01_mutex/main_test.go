package main

import (
	"sync"
	"testing"
)

func TestSafeCounterMutex(t *testing.T) {
	sc := safeCounter{
		counts: make(map[string]int),
		mu:     &sync.Mutex{},
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			sc.inc("emails_sent")
		}()
		go func() {
			defer wg.Done()
			_ = sc.val("emails_sent")
		}()
	}
	wg.Wait()

	if got := sc.val("emails_sent"); got != 50 {
		t.Fatalf("expected 50, got %d", got)
	}
}
