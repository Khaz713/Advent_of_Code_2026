package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type cord struct {
	x int
	y int
}

type aliasPair struct {
	a string
	b string
}

func main() {
	input, err := os.Open("Day_7/input.txt")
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

	cordsMap := make(map[string]cord)
	var unresolvedInstructions []string
	for _, line := range rawInput {
		if strings.Split(line, " ")[2] == "at" {
			x, _ := strconv.Atoi(strings.Split(strings.Split(line, " ")[3], ",")[0])
			y, _ := strconv.Atoi(strings.Split(strings.Split(line, " ")[3], ",")[1])
			cordsMap[strings.Split(line, " ")[0]] = cord{x, y}
		} else {
			unresolvedInstructions = append(unresolvedInstructions, line)
		}
	}
	fmt.Println("Initial anchors:", len(cordsMap))

	var aliases []aliasPair

	sameBaseAndOffset := make(map[string][]string)
	sameTargetAndOffset := make(map[string][]string)
	sameEndpoints := make(map[string][]string)

	for _, line := range unresolvedInstructions {
		parts := strings.Fields(line)
		if len(parts) >= 5 && parts[3] == "from" {
			target := parts[0]
			offset := parts[2]
			base := parts[4]

			k1 := base + "#" + offset
			sameBaseAndOffset[k1] = append(sameBaseAndOffset[k1], target)

			k2 := target + "#" + offset
			sameTargetAndOffset[k2] = append(sameTargetAndOffset[k2], base)

		} else if len(parts) >= 6 && parts[2] == "between" {
			mid := parts[0]
			p1, p2 := parts[3], parts[5]
			if p1 > p2 {
				p1, p2 = p2, p1
			}
			k := p1 + "#" + p2
			sameEndpoints[k] = append(sameEndpoints[k], mid)
		}
	}

	for _, group := range sameBaseAndOffset {
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				aliases = append(aliases, aliasPair{group[i], group[j]})
			}
		}
	}
	for _, group := range sameTargetAndOffset {
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				aliases = append(aliases, aliasPair{group[i], group[j]})
			}
		}
	}
	for _, group := range sameEndpoints {
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				aliases = append(aliases, aliasPair{group[i], group[j]})
			}
		}
	}

	for len(unresolvedInstructions) > 0 {
		stillUnresolved := []string{}
		progress := false

		for _, line := range unresolvedInstructions {
			instruction := strings.Split(line, " ")
			if instruction[2] != "at" && instruction[2] != "between" {
				_, ok1 := cordsMap[instruction[0]]
				_, ok2 := cordsMap[instruction[4]]
				if ok1 && ok2 {
					progress = true
					continue
				}
				x, _ := strconv.Atoi(strings.Split(instruction[2], ",")[0])
				y, _ := strconv.Atoi(strings.Split(instruction[2], ",")[1])
				if ok2 {
					oldCords := cordsMap[instruction[4]]
					cordsMap[instruction[0]] = cord{oldCords.x + x, oldCords.y + y}
					progress = true
				} else if ok1 {
					oldCords := cordsMap[instruction[0]]
					cordsMap[instruction[4]] = cord{oldCords.x - x, oldCords.y - y}
					progress = true
				} else {
					stillUnresolved = append(stillUnresolved, line)
				}
			} else if instruction[2] == "between" {
				cord1, ok1 := cordsMap[instruction[0]]
				cord2, ok2 := cordsMap[instruction[3]]
				cord3, ok3 := cordsMap[instruction[5]]
				if ok1 && ok2 && ok3 {
					progress = true
					continue
				} else if ok2 && ok3 {
					cordsMap[instruction[0]] = midpoint(cord2, cord3)
					progress = true
				} else if ok1 && ok2 {
					cordsMap[instruction[5]] = findMissingEndpoint(cord1, cord2)
					progress = true
				} else if ok1 && ok3 {
					cordsMap[instruction[3]] = findMissingEndpoint(cord1, cord3)
					progress = true
				} else {
					stillUnresolved = append(stillUnresolved, line)
				}
			}
		}

		for _, pair := range aliases {
			posA, okA := cordsMap[pair.a]
			posB, okB := cordsMap[pair.b]

			if okA && !okB {
				cordsMap[pair.b] = posA
				progress = true
			} else if okB && !okA {
				cordsMap[pair.a] = posB
				progress = true
			}
		}

		if !progress {
			break
		}
		unresolvedInstructions = stillUnresolved
	}
	fmt.Println("Unresolved instructions:", len(unresolvedInstructions))
	fmt.Println("SHOVEL:", cordsMap["SHOVEL"])
	fmt.Println("X:", cordsMap["X"])
}

func midpoint(cord1 cord, cord2 cord) cord {
	return cord{(cord1.x + cord2.x) / 2, (cord1.y + cord2.y) / 2}
}

func findMissingEndpoint(midpoint cord, knownPoint cord) cord {
	return cord{2*midpoint.x - knownPoint.x, 2*midpoint.y - knownPoint.y}
}
