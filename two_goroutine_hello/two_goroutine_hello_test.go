package two_goroutine_hello_test

import (
	"fmt"
	"sync"
	"testing"
)

func TestTwoGoroutineChan(t *testing.T) {
	i := 0
	var wg sync.WaitGroup
	wg.Add(2)
	chan1 := make(chan struct{})
	chan2 := make(chan struct{})
	hello := func(name string, input <-chan struct{}, output chan<- struct{}) {
		defer wg.Done()
		for i < 100 {
			<-input
			if i >= 100 {
				break
			}
			i++
			fmt.Printf("%s is saying hello %d\n", name, i)
			output <- struct{}{}
		}
		fmt.Printf("%s is done\n", name)
	}
	go hello("chan1", chan2, chan1)
	go hello("chan2", chan1, chan2)
	chan1 <- struct{}{}
	wg.Wait()
}

func TestTwoGoroutineMutex(t *testing.T) {
	i := 0
	var wg sync.WaitGroup
	wg.Add(2)
	var mu sync.Mutex

	hello := func(name string, odd bool) {
		defer wg.Done()
		for i < 100 {
			mu.Lock()
			if odd && i%2 == 1 {
				fmt.Printf("%s is saying hello\n", name)
				i++
			}
			if !odd && i%2 == 0 {
				fmt.Printf("%s is saying hello\n", name)
				i++
			}
			mu.Unlock()
		}
		
	}

	go hello("goroutine1", true)
	go hello("goroutine2", false)

	wg.Wait()
}
