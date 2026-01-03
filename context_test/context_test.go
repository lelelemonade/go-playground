package contexttest

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestContextTimeOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	go func(ctx context.Context) {
		select {
		case <-ctx.Done():
			fmt.Println("World Done")
		case <-time.After(time.Second * 3):
			fmt.Println("World Timeout")
		}
	}(ctx)
	time.Sleep(time.Second * 2)
	fmt.Println("Hello")
}
