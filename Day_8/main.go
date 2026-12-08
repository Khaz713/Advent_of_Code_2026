package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := os.Open("Day_8/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var rawInput []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		rawInput = append(rawInput, strings.TrimSpace(scanner.Text()))
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}

	seed := []rune(strings.Fields(rawInput[0])[1])
	passStart, _ := strconv.ParseInt(strings.Fields(rawInput[1])[2], 10, 64)
	passLen, _ := strconv.ParseInt(strings.Fields(rawInput[2])[2], 10, 64)

	passStart += 100000000000000

	result := make([]rune, passLen)
	for k := int64(0); k < passLen; k++ {
		targetIdx := (passStart - 1) + k
		result[k] = getCharAt(seed, targetIdx)
	}

	fmt.Println(string(result))

}
func getCharAt(seed []rune, idx int64) rune {
	seedLen := int64(len(seed))

	for idx >= seedLen {

		diff := idx - seedLen
		i := int64((-1.0 + math.Sqrt(1.0+8.0*float64(diff))) / 2.0)

		for seedLen+i*(i+1)/2 <= idx {
			i++
		}
		for seedLen+i*(i-1)/2 > idx {
			i--
		}
		chunkStart := seedLen + i*(i-1)/2
		offset := idx - chunkStart

		idx = (2*i - 2) - offset
	}

	return seed[idx]
}
