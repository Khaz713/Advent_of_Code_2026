package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

func main() {
	input, err := os.Open("Day_10/input.txt")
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
	var regions [][][]rune
	var reg [][]rune
	for _, line := range rawInput {
		if len(line) < 2 {
			regions = append(regions, reg)
			reg = [][]rune{}
		} else {
			reg = append(reg, []rune(line))
		}
	}
	if len(reg) > 0 {
		regions = append(regions, reg)
	}

	timeNeededTotal := 0
	for _, region := range regions {
		labyrinths := splitRegionToLabyrinths(region)
		timeNeededRegion := 0
		for _, labyrinth := range labyrinths {
			shortestRoute := solveLabyrinth(slices.Clone(labyrinth))
			timeNeededRegion += len(shortestRoute)
		}
		if timeNeededTotal == 0 {
			timeNeededTotal = timeNeededRegion
		} else {
			timeNeededTotal *= timeNeededRegion
		}
	}
	fmt.Println(timeNeededTotal)

}

func splitRegionToLabyrinths(region [][]rune) [][][]rune {
	var labyrinths [][][]rune
	labWidth := 1
	for i, tile := range region[1] {
		if i > 1 {
			if tile != '@' {
				labWidth++
			} else {
				labWidth--
				break
			}
		}
	}
	step := labWidth + 1
	numLabyrinths := (len(region[1]) - 1) / step
	for i := range numLabyrinths {
		var labyrinth [][]rune
		for _, line := range region {
			labyrinth = append(labyrinth, slices.Clone(line[i*(labWidth+1):(1+i)*(labWidth+2)-i]))
		}
		labyrinths = append(labyrinths, slices.Clone(labyrinth))
	}

	return slices.Clone(labyrinths)
}

func solveLabyrinth(labyrinth [][]rune) []rune {
	var queue [][]rune
	startingMoves := checkPossibleMovement(1, 1, labyrinth)
	for _, move := range startingMoves {
		queue = append(queue, []rune{move})
	}
	visited := map[[2]int]bool{{1, 1}: true}

	for len(queue) > 0 {
		currentMoves := queue[0]
		queue = queue[1:]
		x, y := makeMoves(currentMoves)

		if labyrinth[y][x] == 'S' {
			return currentMoves
		}

		for _, move := range checkPossibleMovement(x, y, labyrinth) {
			nextMoves := append(slices.Clone(currentMoves), move)
			nx, ny := makeMoves(nextMoves)
			if !visited[[2]int{nx, ny}] {
				visited[[2]int{nx, ny}] = true
				queue = append(queue, nextMoves)
			}
		}
	}
	return nil

}

func checkPossibleMovement(x, y int, labyrinth [][]rune) []rune {
	var possibleMovements []rune
	if labyrinth[y-1][x] == '.' || labyrinth[y-1][x] == 'S' {
		possibleMovements = append(possibleMovements, 'U')
	}
	if labyrinth[y][x+1] == '.' || labyrinth[y][x+1] == 'S' {
		possibleMovements = append(possibleMovements, 'R')
	}
	if labyrinth[y+1][x] == '.' || labyrinth[y+1][x] == 'S' {
		possibleMovements = append(possibleMovements, 'D')
	}
	if labyrinth[y][x-1] == '.' || labyrinth[y][x-1] == 'S' {
		possibleMovements = append(possibleMovements, 'L')
	}
	return possibleMovements
}

func makeMoves(moves []rune) (int, int) {
	x, y := 1, 1
	for _, move := range moves {
		if move == 'U' {
			y--
		} else if move == 'R' {
			x++
		} else if move == 'D' {
			y++
		} else if move == 'L' {
			x--
		}
	}
	return x, y
}
