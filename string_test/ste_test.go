package stringtest

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMatchNikki(t *testing.T) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("input: ")
	nikkiLeft, nikkiRight := -1, -1
	topMatchName := "NO MATCH"
	topMatchDuration := 0

	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		if len(input) == 0 {
			fmt.Println("output:")
			fmt.Println(topMatchName)
			return
		}
		strArray:=strings.Split(input," ")
		if nikkiLeft==-1&&nikkiRight==-1{
			nikkiLeft,_=strconv.Atoi(strArray[1])
			nikkiRight,_=strconv.Atoi(strArray[2])
		}else{
			currentLeft,_:=strconv.Atoi(strArray[1])
			currentRight,_:=strconv.Atoi(strArray[2])
			if currentRight<=nikkiLeft||currentLeft>=nikkiRight{
				continue
			}
			currentMatchDuration:=min(nikkiRight,currentRight)-max(nikkiLeft,currentLeft)
			if currentMatchDuration>topMatchDuration{
				topMatchDuration=currentMatchDuration
				topMatchName=strArray[0]
			}
		}
	}
}

func TestStr(t *testing.T) {
	s := "12345"
	for _, v := range s {
		fmt.Println(v)
		v = '1'
	}
	fmt.Println(s)
}

func TestSplit(t *testing.T) {
	fmt.Println(split([]int{17, 3, 5, 12, 0}))
}

func split(input []int) (idx int) {
	left := 0
	right := 0
	for _, v := range input {
		right += v
	}
	minDiff := abs(right, left)
	for i, v := range input {
		left += v
		right -= v
		if abs(right, left) < minDiff {
			minDiff = abs(right, left)
			idx = i + 1
		}
	}
	return
}

func abs(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}
