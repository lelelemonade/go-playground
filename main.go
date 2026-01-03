package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("input: ")
	nikkiLeft, nikkiRight := -1, -1
	topMatchName := "NO MATCH"
	topMatchDuration := 0
	topMatchStartTime := 0

	for {
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		if input == "\n" {
			fmt.Println("output:")
			fmt.Println(topMatchName)
			return
		}

		strArray := strings.Split(strings.TrimSuffix(input, "\n"), " ")
		if nikkiLeft == -1 && nikkiRight == -1 {
			nikkiLeft, _ = strconv.Atoi(strArray[1])
			nikkiRight, _ = strconv.Atoi(strArray[2])
		} else {
			currentLeft, _ := strconv.Atoi(strArray[1])
			currentRight, _ := strconv.Atoi(strArray[2])
			if currentRight <= nikkiLeft || currentLeft >= nikkiRight {
				continue
			}
			currentMatchDuration := min(nikkiRight, currentRight) - max(nikkiLeft, currentLeft)

			if currentRight-currentLeft < 30 {
				continue
			}

			if currentMatchDuration == topMatchDuration {
				if currentLeft < topMatchStartTime {
					topMatchName = strArray[0]
					topMatchStartTime = currentLeft
				}
			} else if currentMatchDuration > topMatchDuration {
				topMatchDuration = currentMatchDuration
				topMatchName = strArray[0]
				topMatchStartTime = currentLeft
			}
		}
	}
}
