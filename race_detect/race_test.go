package racedetect

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

func TestRaceTest(t *testing.T) {
	runtime.GOMAXPROCS(1)
	var counter int32
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
			// atomic.AddInt32(&counter,1)
		}()
	}

	wg.Wait()
	fmt.Println("Final Counter:", counter)
}