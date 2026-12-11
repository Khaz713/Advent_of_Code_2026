package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := os.Open("Day_11/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var rawInput []string
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		rawInput = append(rawInput, scanner.Text())
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	err = input.Close()

	acc := 2026
	commands := make([][]string, 0)
	for _, line := range rawInput {
		commands = append(commands, strings.Fields(line)[2:])
	}
	for _, command := range commands {
		commandResult := processCommand(command, acc)
		if commandResult == 0 {
			continue
		}
		acc = commandResult
	}
	fmt.Println(acc)
	slices.Reverse(commands)
	fmt.Println(solvePart2(commands, 2026))
}
func processCommand(command []string, acc int) int {
	conditionMet := true
	if len(command) > 3 {
		var numberToCompare int
		if command[4] == "acc" {
			numberToCompare, _ = strconv.Atoi(command[6])
			if command[5] == ">" {
				if acc > numberToCompare {
					conditionMet = true
				} else {
					conditionMet = false
				}
			} else {
				if acc < numberToCompare {
					conditionMet = true
				} else {
					conditionMet = false
				}
			}
		} else {
			numberToCompare, _ = strconv.Atoi(command[4])
			if command[5] == ">" {
				if acc < numberToCompare {
					conditionMet = true
				} else {
					conditionMet = false
				}
			} else {
				if acc > numberToCompare {
					conditionMet = true
				} else {
					conditionMet = false
				}
			}
		}

	}
	if conditionMet {
		var number int
		if command[0] == "acc" {
			number, _ = strconv.Atoi(command[2])
			if command[1] == "+" {
				return acc + number
			} else {
				return acc - number
			}
		} else {
			number, _ = strconv.Atoi(command[0])
			if command[1] == "+" {
				return number + acc
			} else {
				return number - acc
			}
		}
	}
	return 0
}

func solvePart2(commands [][]string, target int) int {
	validIntervals := make([][]int, 0)
	validIntervals = append(validIntervals, []int{target, target})
	for _, line := range commands {
		nextIntervals := make([][]int, 0)
		operation := line[1]
		var X int
		if line[0] == "acc" {
			X, _ = strconv.Atoi(line[2])
		} else {
			X, _ = strconv.Atoi(line[0])
		}

		for _, interval := range validIntervals {
			if len(line) < 4 {
				undone := undoMath(interval, operation, X)
				nextIntervals = append(nextIntervals, undone)
			} else {
				Y, _ := strconv.Atoi(line[6])
				undone := undoMath(interval, operation, X)
				runA := undone[0]
				runB := undone[1]
				if line[5] == "<" {
					runB = int(math.Min(float64(runB), float64(Y-1)))
				} else {
					runA = int(math.Max(float64(runA), float64(Y+1)))
				}
				if runA <= runB {
					nextIntervals = append(nextIntervals, []int{runA, runB})
				}

				skipA := interval[0]
				skipB := interval[1]

				if line[5] == "<" {
					skipA = int(math.Max(float64(skipA), float64(Y)))
				} else {
					skipB = int(math.Min(float64(skipB), float64(Y)))
				}
				if skipA <= skipB {
					nextIntervals = append(nextIntervals, []int{skipA, skipB})
				}
			}
		}

		validIntervals = mergeIntervals(nextIntervals)
	}
	totalCount := 0
	for _, interval := range validIntervals {
		totalCount += interval[1] - interval[0] + 1
	}
	return totalCount
}

func undoMath(intervals []int, operation string, X int) []int {
	if operation == "+" {
		return []int{intervals[0] - X, intervals[1] - X}
	} else {
		return []int{X - intervals[1], X - intervals[0]}
	}

}

func mergeIntervals(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	slices.SortFunc(intervals, func(a, b []int) int {
		return cmp.Compare(a[0], b[0])
	})

	merged := [][]int{{intervals[0][0], intervals[0][1]}}
	for _, curr := range intervals[1:] {
		last := merged[len(merged)-1]
		if curr[0] <= last[1]+1 {
			last[1] = max(last[1], curr[1])
		} else {
			merged = append(merged, []int{curr[0], curr[1]})
		}
	}
	return merged
}
