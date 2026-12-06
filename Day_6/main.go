package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"math"
	"os"
	"strconv"
	"strings"
)

type point struct{ x, y int }

func main() {

	input, err := os.Open("Day_6/input.txt")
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
	//fmt.Println(rawInput)

	lightsMap := make(map[int]map[int]bool)

	for _, line := range rawInput {
		key, _ := strconv.Atoi(strings.Split(line, "-")[0])
		value := strings.SplitSeq(strings.Split(line, "-")[1], ",")
		for v := range value {
			vInt, _ := strconv.Atoi(v)
			if _, ok := lightsMap[key]; !ok {
				lightsMap[key] = make(map[int]bool)
			}
			if _, ok := lightsMap[vInt]; !ok {
				lightsMap[vInt] = make(map[int]bool)
			}
			lightsMap[key][vInt] = true
			lightsMap[vInt][key] = true
		}
	}

	fmt.Println(lightsMap[2026])

	tempLightsMap := make(map[int]map[int]bool)
	for key, value := range lightsMap {
		tempLightsMap[key] = maps.Clone(value)
	}
	for {
		toRemove := make([]int, 0)
		for key, value := range tempLightsMap {
			if len(value) < 4 {
				toRemove = append(toRemove, key)
			}
		}
		for _, key := range toRemove {
			for k := range tempLightsMap[key] {
				delete(tempLightsMap[k], key)
			}
			delete(tempLightsMap, key)
		}
		if len(tempLightsMap) == 1 {
			break
		}
	}
	fmt.Println(tempLightsMap)
	fmt.Println(locate(lightsMap, 2026))

}

func bfs(graph map[int]map[int]bool, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for next := range graph[cur] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[cur] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func locate(lightsMap map[int]map[int]bool, target int) (point, bool) {
	n := int(math.Round(math.Sqrt(float64(len(lightsMap)))))

	cornerA := -1
	for id, nbrs := range lightsMap {
		if len(nbrs) == 2 {
			cornerA = id
			break
		}
	}
	distA := bfs(lightsMap, cornerA)

	cornerB := -1
	for id, nbrs := range lightsMap {
		if len(nbrs) == 2 && distA[id] == n-1 {
			cornerB = id
			break
		}
	}
	distB := bfs(lightsMap, cornerB)

	local := make(map[int]point, len(lightsMap))
	for id := range lightsMap {
		row := (distA[id] + distB[id] - (n - 1)) / 2
		col := distA[id] - row
		local[id] = point{col, row}
	}

	known := []struct {
		id int
		at point
	}{
		{1, point{47, 30}},
		{2, point{29, 59}},
		{3, point{56, 35}},
	}

	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				transform := func(id int) point {
					p := local[id]
					a, b := p.x, p.y
					if swap {
						a, b = b, a
					}
					return point{sx * a, sy * b}
				}

				t := transform(known[0].id)
				offX := known[0].at.x - t.x
				offY := known[0].at.y - t.y

				place := func(id int) point {
					p := transform(id)
					return point{p.x + offX, p.y + offY}
				}

				if place(known[1].id) == known[1].at && place(known[2].id) == known[2].at {
					return place(target), true
				}
			}
		}
	}
	return point{}, false
}
