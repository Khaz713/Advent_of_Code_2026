package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	input, err := os.Open("Day_3/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	treesGrid := make([][]rune, 0)
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		treesGrid = append(treesGrid, []rune(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	err = input.Close()
	if err != nil {
		log.Fatal(err)
	}
	//fmt.Println(treesGrid[1])

	numNormalSquares := 0
	for i := range treesGrid {
		for j := range treesGrid[i] {
			if treesGrid[i][j] == '#' {
				for k := 1; k < len(treesGrid)-i; k++ {
					if i+k >= len(treesGrid) || j+k >= len(treesGrid[i]) {
						break
					}
					if treesGrid[i+k][j] == '#' && treesGrid[i+k][j+k] == '#' && treesGrid[i][j+k] == '#' {
						numNormalSquares++
					}
				}
			}
		}
	}
	fmt.Println(numNormalSquares)

	numAllSquares := 0

	for i := range treesGrid {
		for j := range treesGrid[i] {
			if treesGrid[i][j] == '#' {
				for k := 1; k < len(treesGrid[i]); k++ {
					if j-k < 0 {
						break
					}
					for l := 1; l < len(treesGrid)-i; l++ {
						if i+l >= len(treesGrid) {
							break
						}
						cornerOne := []int{i + l, j - k}
						if treesGrid[cornerOne[0]][cornerOne[1]] == '#' {
							//fmt.Printf("1: %d\n", cornerOne)
							cornerTwo := []int{cornerOne[0] + k, cornerOne[1] + l}
							if cornerTwo[0] >= len(treesGrid) || cornerTwo[1] >= len(treesGrid[i]) {
								continue
							}
							if treesGrid[cornerTwo[0]][cornerTwo[1]] == '#' {
								//fmt.Printf("2: %d\n", cornerTwo)
								cornerThree := []int{cornerTwo[0] - l, cornerTwo[1] + k}
								if cornerThree[0] >= len(treesGrid) || cornerThree[1] >= len(treesGrid[i]) {
									continue
								}
								if treesGrid[cornerThree[0]][cornerThree[1]] == '#' {
									//fmt.Printf("3: %d\n", cornerThree)
									numAllSquares++
								}
							}
						}
					}
				}
			}
		}
	}
	fmt.Println(numAllSquares)
	fmt.Println(numAllSquares + numNormalSquares)
}
