package main

import (
	"encoding/binary"
	"fmt"
)

func runDay10(lines []string) {
	fmt.Printf("Part 1: %d\n", day10Part1(lines))
	fmt.Printf("Part 2: %d\n", day10Part2(lines))
}

type Direction struct {
	UP    int
	DOWN  int
	RIGHT int
	LEFT  int
}

type Point struct {
	R, C int
}

var directions = []Point{
	{-1, 0},
	{1, 0},
	{0, 1},
	{0, -1},
}

func day10Part1(lines []string) int {
	graph := [][]string{}
	result := 1

	for _, str := range lines {
		if str == "" {
			if len(graph) > 0 {
				result *= solve10(graph)
				graph = nil
			}
			continue
		}

		row := []string{}

		for _, ch := range str {
			row = append(row, string(ch))
		}

		graph = append(graph, row)
	}

	if len(graph) > 0 {
		result *= solve10(graph)
	}

	return result
}

func solve10(graph [][]string) int {
	robots := []Point{}
	shelters := []Point{}

	for r, row := range graph {
		for c, ch := range row {
			switch ch {
			case "@":
				robots = append(robots, Point{r, c})
			case "S":
				shelters = append(shelters, Point{r, c})
			}
		}
	}

	total := 0

	for _, robot := range robots {
		distances := bfs10(graph, robot)

		for _, shelter := range shelters {
			if d, exists := distances[shelter]; exists {
				total += d
			}
		}
	}

	return total
}

func bfs10(graph [][]string, start Point) map[Point]int {
	distance := map[Point]int{start: 0}
	queue := []Point{start}

	for head := 0; head < len(queue); head++ {
		curr := queue[head]

		for _, dir := range directions {
			next := Point{
				R: curr.R + dir.R,
				C: curr.C + dir.C,
			}

			if next.R < 0 || next.R >= len(graph) ||
				next.C < 0 || next.C >= len(graph[next.R]) {
				continue
			}

			if graph[next.R][next.C] == "#" {
				continue
			}

			if _, exists := distance[next]; exists {
				continue
			}

			distance[next] = distance[curr] + 1
			queue = append(queue, next)
		}
	}

	return distance
}

func day10Part2(lines []string) int {
	graph := [][]string{}
	result := 1

	for _, str := range lines {
		if str == "" {
			if len(graph) > 0 {
				result *= solvegroup10(graph)
				graph = nil
			}
			continue
		}

		row := []string{}

		for _, ch := range str {
			row = append(row, string(ch))
		}

		graph = append(graph, row)
	}

	if len(graph) > 0 {
		result *= solvegroup10(graph)
	}

	return result
}

func solvegroup10(graph [][]string) int {
	robots := []Point{}

	for r, row := range graph {
		for c, ch := range row {
			if ch == "@" {
				robots = append(robots, Point{r, c})
			}
		}
	}

	return bfsGroup10(graph, robots)
}

func buildMoves10(graph [][]string) (
	map[Point]int, [][4]int, []int,
) {
	ids := make(map[Point]int)
	cells := []Point{}
	shelters := []int{}

	for r, row := range graph {
		for c, ch := range row {
			if ch != "#" {
				p := Point{r, c}
				ids[p] = len(cells)
				cells = append(cells, p)

				if ch == "S" {
					shelters = append(shelters, ids[p])
				}
			}
		}
	}

	moves := make([][4]int, len(cells))

	for i, p := range cells {
		for d, dir := range directions {
			next := Point{p.R + dir.R, p.C + dir.C}

			if id, exists := ids[next]; exists {
				moves[i][d] = id
			} else {
				moves[i][d] = i
			}
		}
	}

	return ids, moves, shelters
}

func shelterDistances10(moves [][4]int, shelters []int) []int {
	dist := make([]int, len(moves))

	for i := range dist {
		dist[i] = -1
	}

	queue := append([]int{}, shelters...)

	for _, s := range shelters {
		dist[s] = 0
	}

	for head := 0; head < len(queue); head++ {
		curr := queue[head]

		for _, next := range moves[curr] {
			if dist[next] != -1 {
				continue
			}

			dist[next] = dist[curr] + 1
			queue = append(queue, next)
		}
	}

	return dist
}

type SearchState10 struct {
	Key   string
	Steps int
}

func bfsGroup10(graph [][]string, robots []Point) int {
	ids, moves, shelters := buildMoves10(graph)
	dist := shelterDistances10(moves, shelters)

	initial := make([]byte, len(robots)*4)
	h := 0

	for i, robot := range robots {
		id := ids[robot]

		if dist[id] == -1 {
			return -1
		}

		binary.LittleEndian.PutUint32(
			initial[i*4:], uint32(id),
		)

		h = max(h, dist[id])
	}

	start := string(initial)

	best := map[string]int{start: 0}

	buckets := [][]SearchState10{}

	push := func(state SearchState10, priority int) {
		for len(buckets) <= priority {
			buckets = append(buckets, nil)
		}

		buckets[priority] = append(buckets[priority], state)
	}

	push(SearchState10{start, 0}, h)

	for f := 0; f < len(buckets); {
		if len(buckets[f]) == 0 {
			f++
			continue
		}

		last := len(buckets[f]) - 1
		curr := buckets[f][last]
		buckets[f] = buckets[f][:last]

		if curr.Steps != best[curr.Key] {
			continue
		}

		// f = g means h = 0: all robots are sheltered.
		if f == curr.Steps {
			return curr.Steps
		}

		data := []byte(curr.Key)

		for d := 0; d < 4; d++ {
			next := make([]byte, len(data))
			h := 0

			for i := 0; i < len(data); i += 4 {
				id := binary.LittleEndian.Uint32(data[i:])
				nextID := moves[id][d]

				binary.LittleEndian.PutUint32(
					next[i:], uint32(nextID),
				)

				h = max(h, dist[nextID])
			}

			key := string(next)
			g := curr.Steps + 1

			if old, exists := best[key]; exists && old <= g {
				continue
			}

			best[key] = g

			push(SearchState10{key, g}, g+h)
		}
	}

	return -1
}
