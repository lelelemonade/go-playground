package shadowtest

import (
	"fmt"
	"testing"
)

func TestShadow(t *testing.T) {
	a := 1
	{
		a, b := 2, 3
		fmt.Println(a)
		fmt.Println(b)
	}
	fmt.Println(a)
}

func TestShadow2(t *testing.T) {
	a := 1
	a, b := 2, 3

	fmt.Println(a)
	fmt.Println(b)
}
