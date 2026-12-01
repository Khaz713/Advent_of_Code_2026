package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	input, err := os.Open("Day_1/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	unsortedInput := make(map[string]int, 0)
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		unsortedInput[scanner.Text()]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}

	type numbers struct {
		number string
		count  int
	}

	sortedInput := make([]numbers, 0)
	for number, count := range unsortedInput {
		sortedInput = append(sortedInput, numbers{number, count})
	}

	sort.Slice(sortedInput, func(i, j int) bool {
		return sortedInput[i].count > sortedInput[j].count
	})
	num1, _ := strconv.Atoi(sortedInput[0].number)
	num2, _ := strconv.Atoi(sortedInput[1].number)
	num3, _ := strconv.Atoi(sortedInput[2].number)
	fmt.Println(num1 * num2 * num3)

	sortedInputReversed := make([]numbers, 0)
	for i := len(sortedInput) - 1; i >= 0; i-- {
		sortedInputReversed = append(sortedInputReversed, sortedInput[i])
	}
	num1Reversed, _ := strconv.Atoi(sortedInputReversed[0].number)
	num2Reversed, _ := strconv.Atoi(sortedInputReversed[1].number)
	num3Reversed, _ := strconv.Atoi(sortedInputReversed[2].number)
	fmt.Println(num1Reversed * num2Reversed * num3Reversed)

}
