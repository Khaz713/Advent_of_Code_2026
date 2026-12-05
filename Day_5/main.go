package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := os.Open("Day_5/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var buttonsString strings.Builder
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		buttonsString.WriteString(scanner.Text())
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}
	var buttons []string
	for button := range strings.SplitSeq(buttonsString.String(), " ") {
		buttons = append(buttons, strings.Trim(strings.Trim(button, "["), "]"))
	}
	fmt.Println(buttons)
	var display []rune

	numbers := make([]int, 0)
	for _, button := range buttons {
		num, err := strconv.Atoi(button)
		if err == nil {
			numbers = append(numbers, num)
		}
	}
	fmt.Println(numbers)

	uniqueNumbers := make(map[int]bool)

	for i := range 3 {
		for _, button := range buttons {
			display = []rune{'0'}
			display = newDisplay(slices.Clone(display), button)
			if i >= 1 {
				tempDisplay1 := slices.Clone(display)
				for _, button1 := range buttons {
					display = newDisplay(slices.Clone(tempDisplay1), button1)
					if i >= 2 {
						tempDisplay2 := slices.Clone(display)
						for _, button2 := range buttons {
							display = newDisplay(slices.Clone(tempDisplay2), button2)

							resultNum, _ := strconv.Atoi(string(display))
							if _, exists := uniqueNumbers[resultNum]; !exists {
								uniqueNumbers[resultNum] = true
							}
							display = tempDisplay2
						}
						display = tempDisplay1
					} else {
						resultNum, _ := strconv.Atoi(string(display))
						if _, exists := uniqueNumbers[resultNum]; !exists {
							uniqueNumbers[resultNum] = true
						}
						display = tempDisplay1
					}
				}

			} else {
				resultNum, _ := strconv.Atoi(string(display))
				if _, exists := uniqueNumbers[resultNum]; !exists {
					uniqueNumbers[resultNum] = true
				}
			}
		}

	}

	total := 0
	for num := range uniqueNumbers {
		total += num
	}
	fmt.Println(total)

	uniqueNumbers2 := make(map[int]bool)
	queue := [][]rune{[]rune{'0'}}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, button := range buttons {
			next := newDisplay(slices.Clone(current), button)
			nextNum, _ := strconv.Atoi(string(next))
			_, inUniqueNums := uniqueNumbers2[nextNum]
			if len(next) < 5 && !inUniqueNums {
				queue = append(queue, next)
				uniqueNumbers2[nextNum] = true
			}
		}
	}
	total = 0
	for num := range uniqueNumbers2 {
		total += num
	}
	fmt.Println(total)
}

func newDisplay(display []rune, button string) []rune {
	_, isNum := strconv.Atoi(button)
	if display[0] == '0' && len(display) == 1 {
		if isNum == nil {
			display[0] = rune(button[0])
		} else if strings.Contains(button, "->") {
			originalNum := strings.Split(button, "->")[0]
			newNum := strings.Split(button, "->")[1]
			for i, digit := range display {
				if string(digit) == originalNum {
					display[i] = rune(newNum[0])
				}
			}
		}
		return display
	}
	if button == "oct" {
		display = convertOct(display)
	} else if button == "bksp" {
		if len(display) > 1 {
			display = display[:len(display)-1]
		} else {
			display = []rune{'0'}
		}
	} else if strings.Contains(button, "->") {
		originalNum := strings.Split(button, "->")[0]
		newNum := strings.Split(button, "->")[1]
		for i, digit := range display {
			if string(digit) == originalNum {
				display[i] = rune(newNum[0])
			}
		}
	} else if isNum == nil {
		if len(display) == 1 && display[0] == '0' {
			display[0] = rune(button[0])
		} else {
			display = append(display, rune(button[0]))
		}
	} else if rune(button[0]) == '*' {
		displayNum, _ := strconv.Atoi(string(display))
		multiplier, _ := strconv.Atoi(string(button[1]))
		result := displayNum * multiplier
		display = []rune(strconv.Itoa(result))
	} else if rune(button[0]) == '/' {
		displayNum, _ := strconv.Atoi(string(display))
		divider, _ := strconv.Atoi(string(button[1]))
		displayNum = displayNum / divider
		display = []rune(strconv.Itoa(displayNum))
	}
	return display
}

func convertOct(display []rune) []rune {
	num, _ := strconv.Atoi(string(display))
	octNum, _ := strconv.Atoi(fmt.Sprintf("%o", num))
	return []rune(strconv.Itoa(octNum))
}
