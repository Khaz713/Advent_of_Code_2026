package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	waypoints := make(map[rune]int, 0)
	waypoints['r'] = 1
	waypoints['o'] = 2
	waypoints['y'] = 3
	waypoints['g'] = 4
	waypoints['b'] = 5
	waypoints['v'] = 6

	input, err := os.Open("Day_2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	var robotProgram string
	scanner := bufio.NewScanner(input)
	if scanner.Scan() {
		robotProgram = scanner.Text()
		if err := scanner.Err(); err != nil {
			log.Fatal(err)
		}
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(robotProgram)
	distance := 0
	currentPosition := 1
	for _, letter := range []rune(robotProgram) {
		if currentPosition == waypoints[letter] {
			distance += 6
		} else if currentPosition > waypoints[letter] {
			distance += (6 - currentPosition) + waypoints[letter]
		} else {
			distance += waypoints[letter] - currentPosition
		}
		currentPosition = waypoints[letter]
	}
	fmt.Println(distance)

	newProgramWaypoints := make(map[rune]map[int]rune)
	newProgramWaypoints['r'] = map[int]rune{6: 'r', 1: 'o', 2: 'y', 3: 'g', 4: 'b', 5: 'v'}
	newProgramWaypoints['o'] = map[int]rune{6: 'o', 5: 'r', 1: 'y', 2: 'g', 3: 'b', 4: 'v'}
	newProgramWaypoints['y'] = map[int]rune{6: 'y', 5: 'o', 4: 'r', 1: 'g', 2: 'b', 3: 'v'}
	newProgramWaypoints['g'] = map[int]rune{6: 'g', 5: 'y', 4: 'o', 3: 'r', 1: 'b', 2: 'v'}
	newProgramWaypoints['b'] = map[int]rune{6: 'b', 1: 'v', 5: 'g', 4: 'y', 3: 'o', 2: 'r'}
	newProgramWaypoints['v'] = map[int]rune{6: 'v', 5: 'b', 4: 'g', 3: 'y', 2: 'o', 1: 'r'}

	programMap := make(map[rune]int, 0)
	for _, letter := range []rune(robotProgram) {
		programMap[letter]++
	}
	newRobotProgram := make([]rune, 0)
	distance = 0
	currentRune := 'r'
	for range []rune(robotProgram) {
		for i := range 7 {
			runeChoice := newProgramWaypoints[currentRune][6-i]
			if programMap[runeChoice] > 0 {
				newRobotProgram = append(newRobotProgram, runeChoice)
				currentRune = runeChoice
				programMap[runeChoice]--
				distance += 6 - i
				break
			}
		}
	}
	fmt.Println(string(newRobotProgram))
	fmt.Println(distance)

}
