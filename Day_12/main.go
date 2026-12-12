package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type schematics struct {
	roomSchematicsMap map[rune][][][]rune
}

func main() {
	input, err := os.Open("Day_12/input.txt")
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

	roomSchematics := make(map[rune][][][]rune)
	sch := schematics{roomSchematicsMap: roomSchematics}

	var currentRoomChar rune
	var firstGrid, secondGrid, end bool
	var recursiveGrid, mundaneGrid [][]rune

	for _, line := range rawInput {
		if strings.Split(line, " ")[0] == "Room" {
			currentRoomChar = rune(line[6])
			roomSchematics[currentRoomChar] = make([][][]rune, 2)
			firstGrid, secondGrid, end = false, false, false
			mundaneGrid = [][]rune{}
			recursiveGrid = [][]rune{}
		} else if len(line) < 2 {
			if !firstGrid {
				firstGrid = true
			} else if !secondGrid {
				secondGrid = true
				roomSchematics[currentRoomChar][0] = recursiveGrid
			} else if !end {
				end = true
				roomSchematics[currentRoomChar][1] = mundaneGrid
			}
		} else if firstGrid && !secondGrid && !end {
			recursiveGrid = append(recursiveGrid, []rune(line))
		} else if firstGrid && secondGrid && !end {
			mundaneGrid = append(mundaneGrid, []rune(line))
		}
	}
	if len(mundaneGrid) > 0 {
		roomSchematics[currentRoomChar][1] = mundaneGrid
	}
	fmt.Println(sch.roomSchematicsMap['T'])
	test := sch.recursiveExpansion('T', 4)
	fmt.Println(len(test))

}

func (sch *schematics) recursiveExpansion(roomName rune, times int) [][]rune {
	base := sch.roomSchematicsMap[roomName][0]
	result := [][]rune{}
	currentLine := [][]rune{}
	for range times {
		for _, line := range base {
			for _, char := range line {
				if len(currentLine) == 0 {
					currentLine = slices.Clone(sch.roomSchematicsMap[char][0])
				} else {
					currentLine = joinHorizontally(currentLine, sch.roomSchematicsMap[char][0])
				}
			}
			result = slices.Concat(result, currentLine)
			currentLine = [][]rune{}
		}
		base = result
		result = [][]rune{}
	}
	return base
}

func joinHorizontally(left, right [][]rune) [][]rune {
	result := make([][]rune, len(left))
	for i := range left {
		result[i] = slices.Concat(left[i], right[i])
	}
	return result
}
