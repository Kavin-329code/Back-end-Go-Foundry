package main

import (
	"sync"
	"testing"
)

func TestSafeCounterRWMutex(t *testing.T) {
	sc := safeCounter{
		counts: make(map[string]int),
		mu:     &sync.RWMutex{},
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(4)
		go func() {
			defer wg.Done()
			sc.inc("welcome")
		}()
		go func() {
			defer wg.Done()
			sc.inc("reset_email")
		}()
		go func() {
			defer wg.Done()
			_ = sc.val("welcome")
		}()
		go func() {
			defer wg.Done()
			_ = sc.total()
		}()
	}
	wg.Wait()

	if got := sc.val("welcome"); got != 50 {
		t.Fatalf("expected welcome=50, got %d", got)
	}
	if got := sc.total(); got != 100 {
		t.Fatalf("expected total=100, got %d", got)
	}

	sc.reset("welcome")
	if got := sc.val("welcome"); got != 0 {
		t.Fatalf("expected welcome=0 after reset, got %d", got)
	}
	if got := sc.total(); got != 50 {
		t.Fatalf("expected total=50 after reset, got %d", got)
	}
}
