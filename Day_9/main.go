package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

/*
# is an obstruction; no traces can pass through this tile.
. is a damaged trace. A trace clearly was supposed to be here, but you can't tell what shape it needs to be.
| is a vertical trace. It connects to the tiles above and below it.
- is a horizontal trace. It connects to its left and right.
The last four types of tiles are all corner-shaped traces:
F connects to the tile below it and the tile to the right.
7 connects to the tile below it and the tile to the left.
L connects to the tile above it and the tile to the right.
J connects to the tile above it and the tile to the left.

| takes 2 microseconds to print.
- takes 3 microseconds to print.
F takes 5 microseconds to print.
7 takes 7 microseconds to print.
L takes 11 microseconds to print.
J takes 13 microseconds to print.
*/

func main() {
	input, err := os.Open("Day_9/input.txt")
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
	if err != nil {
		log.Fatal(err)
	}

	var grid [][]rune

	for _, line := range rawInput {
		grid = append(grid, []rune(line))
	}

	xMax := len(grid[0]) - 1
	yMax := len(grid) - 1

	setCorners(grid, xMax, yMax)

	progress := true

	for progress {
		progress = setLines(grid, xMax, yMax)
	}

	for _, line := range grid {
		fmt.Println(string(line))
	}

	printTimes := make(map[rune]int)
	printTimes['|'] = 2
	printTimes['-'] = 3
	printTimes['F'] = 5
	printTimes['7'] = 7
	printTimes['L'] = 11
	printTimes['J'] = 13

	totalPrintTime := 0

	for y, line := range grid {
		for x, tile := range line {
			totalPrintTime += printTimes[tile] * (1 + y + (1000 * x))
		}
	}
	fmt.Println("Total print time:", totalPrintTime, "microseconds")

}

func setCorners(grid [][]rune, xMax, yMax int) {
	if grid[0][0] == '.' {
		grid[0][0] = 'F'
	}
	if grid[0][xMax] == '.' {
		grid[0][xMax] = '7'
	}
	if grid[yMax][xMax] == '.' {
		grid[yMax][xMax] = 'J'
	}
	if grid[yMax][0] == '.' {
		grid[yMax][0] = 'L'
	}
}
func setLines(grid [][]rune, xMax, yMax int) bool {
	progress := false
	for y, line := range grid {
		for x, tile := range line {
			if tile == '.' {
				newTile := deduceTrace(grid, xMax, yMax, x, y)
				if newTile != '.' {
					grid[y][x] = newTile
					progress = true
				}
			}
		}
	}
	return progress
}

func deduceTrace(grid [][]rune, xMax, yMax, x, y int) rune {
	var up, down, left, right bool
	var upBlocked, downBlocked, leftBlocked, rightBlocked bool
	if y != 0 && grid[y-1][x] != '.' && grid[y-1][x] != '#' && grid[y-1][x] != '-' && grid[y-1][x] != 'L' && grid[y-1][x] != 'J' {
		up = true
	}
	if y == 0 || grid[y-1][x] == '#' || grid[y-1][x] == '-' || grid[y-1][x] == 'L' || grid[y-1][x] == 'J' {
		upBlocked = true
	}
	if y != yMax && grid[y+1][x] != '.' && grid[y+1][x] != '#' && grid[y+1][x] != '-' && grid[y+1][x] != 'F' && grid[y+1][x] != '7' {
		down = true
	}
	if y == yMax || grid[y+1][x] == '#' || grid[y+1][x] == '-' || grid[y+1][x] == 'F' || grid[y+1][x] == '7' {
		downBlocked = true
	}
	if x != 0 && grid[y][x-1] != '.' && grid[y][x-1] != '#' && grid[y][x-1] != '|' && grid[y][x-1] != 'J' && grid[y][x-1] != '7' {
		left = true
	}
	if x == 0 || grid[y][x-1] == '#' || grid[y][x-1] == '|' || grid[y][x-1] == 'J' || grid[y][x-1] == '7' {
		leftBlocked = true
	}
	if x != xMax && grid[y][x+1] != '.' && grid[y][x+1] != '#' && grid[y][x+1] != '|' && grid[y][x+1] != 'F' && grid[y][x+1] != 'L' {
		right = true
	}
	if x == xMax || grid[y][x+1] == '#' || grid[y][x+1] == '|' || grid[y][x+1] == 'F' || grid[y][x+1] == 'L' {
		rightBlocked = true
	}

	if (up && down && !left && !right) || (leftBlocked && rightBlocked && !upBlocked && !downBlocked) {
		return '|'
	}
	if (left && right && !up && !down) || (upBlocked && downBlocked && !rightBlocked && !leftBlocked) {
		return '-'
	}
	if (up && right && !down && !left) || (leftBlocked && downBlocked && !upBlocked && !rightBlocked) {
		return 'L'
	}
	if (down && left && !up && !right) || (upBlocked && rightBlocked && !leftBlocked && !downBlocked) {
		return '7'
	}
	if (up && left && !down && !right) || (rightBlocked && downBlocked && !upBlocked && !leftBlocked) {
		return 'J'
	}
	if (down && right && !up && !left) || (upBlocked && leftBlocked && !rightBlocked && !downBlocked) {
		return 'F'
	}

	return '.'
}
