package main

import (
	"fmt"
	"strconv"
	"strings"
)

func runDay06(lines []string) {
	fmt.Printf("Part 1: %d\n", day06Part1(lines))
	val1, val2 := day06Part2(lines)
	fmt.Printf("Part 2: (%d,%d)\n", val1, val2)
}

func map_center(m map[int]int) (maxKey int, maxVal int, ok bool) {
	if len(m) == 0 {
		return 0, 0, false
	}

	first := true
	for k, v := range m {
		if first || v > maxVal {
			maxKey = k
			maxVal = v
			first = false
		}
	}

	return maxKey, maxVal, true
}

func multi_bfs(queue []int, seen map[int]bool, graph map[int][]int, distance map[int]int) {
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]

		neighbours := graph[parent]

		for _, node := range neighbours {
			if !seen[node] {
				queue = append(queue, node)
				seen[node] = true
				distance[node] = distance[parent] + 1
			}

		}

	}
}

func day06Part1(lines []string) int {
	graph := make(map[int][]int)

	for _, line := range lines {
		parts := strings.Split(line, "-")
		a, _ := strconv.Atoi(parts[0])

		for _, neighbour := range strings.Split(parts[1], ",") {
			b, _ := strconv.Atoi(neighbour)

			graph[a] = append(graph[a], b)
			graph[b] = append(graph[b], a)
		}
	}

	queue := []int{}
	seen := map[int]bool{}
	distance := map[int]int{}

	for node, neighbours := range graph {
		if len(neighbours) < 4 {
			queue = append(queue, node)
			seen[node] = true
			distance[node] = 0
		}
	}

	multi_bfs(queue, seen, graph, distance)

	maxKey, _, _ := map_center(distance)

	return maxKey
}

func day06Part2(lines []string) (int, int) {
	graph := make(map[int][]int)

	for _, line := range lines {
		parts := strings.Split(line, "-")
		a, _ := strconv.Atoi(parts[0])

		for _, neighbour := range strings.Split(parts[1], ",") {
			b, _ := strconv.Atoi(neighbour)

			graph[a] = append(graph[a], b)
			graph[b] = append(graph[b], a)
		}
	}

	four_corners := []int{}

	for node, neighbours := range graph {
		if len(neighbours) == 2 {
			four_corners = append(four_corners, node)
		}
	}

	a := four_corners[0]
	distA := map[int]int{a: 0}
	queue := []int{a}
	seen := map[int]bool{a: true}
	multi_bfs(queue, seen, graph, distA)

	b := four_corners[1]
	for _, corner := range four_corners[1:] {
		if distA[corner] < distA[b] {
			b = corner
		}
	}

	distB := map[int]int{b: 0}
	queue = []int{b}
	seen = map[int]bool{b: true}
	multi_bfs(queue, seen, graph, distB)

	type Point struct {
		X, Y int
	}

	coords := map[int]Point{}

	w := distA[b]
	x, y := 0, 0
	for node, _ := range seen {
		x = (distA[node] - distB[node] + w) / 2
		y = (distA[node] + distB[node] - w) / 2
		coords[node] = Point{X: x, Y: y}
	}

	for t := Original; t <= Reflection4; t++ {
		nx, ny := t.Apply(coords[1].X, coords[1].Y)

		dx := 47 - nx
		dy := 30 - ny

		x2, y2 := t.Apply(coords[2].X, coords[2].Y)
		x2 += dx
		y2 += dy

		x3, y3 := t.Apply(coords[3].X, coords[3].Y)
		x3 += dx
		y3 += dy

		if x2 == 29 && y2 == 59 && x3 == 56 && y3 == 35 {
			X, Y := t.Apply(coords[2026].X, coords[2026].Y)
			return X + dx, Y + dy
		}

	}

	return coords[2026].X, coords[2026].Y
}

type Transformation int

const (
	Original Transformation = iota
	Rotation90
	Rotation180
	Rotation270
	Reflection1
	Reflection2
	Reflection3
	Reflection4
)

func (t Transformation) Apply(x, y int) (int, int) {
	switch t {
	case Original:
		return x, y
	case Rotation90:
		return -y, x
	case Rotation180:
		return -x, -y
	case Rotation270:
		return y, -x
	case Reflection1:
		return -x, y
	case Reflection2:
		return x, -y
	case Reflection3:
		return y, x
	case Reflection4:
		return -y, -x
	default:
		return x, y
	}
}
