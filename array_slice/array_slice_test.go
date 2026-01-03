package arrayslice

import (
	"fmt"
	"testing"
)

type Jajas int

const  (
	Test Jajas= iota
)

func TestArray(t *testing.T) {
	arr:=[]int{1,2,3,4,5}
	fmt.Println(append(arr,0))
}

func TestSlice(t *testing.T) {
	a:=[]int{1,2,3}
	fmt.Println(a)
	modifySlice(a[1:2])
	fmt.Println(a)
}

func modifySlice(a []int){
	fmt.Println(a)
	a[0]=0
	a=append(a, 4,5,6,7,8)
	fmt.Println(a)
}

func TestMap(t *testing.T) {
	s:=map[int]int{1:1}
}