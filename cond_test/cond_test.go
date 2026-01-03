package condtest

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCond(t *testing.T) {

	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	done := false

	go func() {
		mu.Lock()
		defer mu.Unlock()
		for !done {
			cond.Wait() // Wait for the condition to be signaled
		}
		fmt.Println("Condition met!")
	}()

	go func() {
		time.Sleep(2 * time.Second) // Simulate some work
		mu.Lock()
		done = true
		cond.Signal() // Signal the condition variable
		mu.Unlock()
	}()

	// Wait for the signaling Goroutine to finish
	time.Sleep(3 * time.Second)
}