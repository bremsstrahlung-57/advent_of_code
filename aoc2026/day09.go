package main

import (
	"fmt"
)

func runDay09(lines []string) {
	fmt.Printf("Part 1: %d\n", day09Part1(lines))
	fmt.Printf("Part 2: %d\n", day09Part2(lines))
}

const (
	U = 1 << iota // 0001
	R             // 0010
	D             // 0100
	L             // 1000
)

var shapes = map[byte]int{
	'|': U | D,
	'-': L | R,
	'F': D | R,
	'7': D | L,
	'L': U | R,
	'J': U | L,
	'#': 0,
}

var costs = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func day09Part1(lines []string) int {
	grid := make([][]byte, len(lines))

	for i, line := range lines {
		grid[i] = []byte(line)
	}

	repair(grid)

	total := 0

	for r, row := range grid {
		for c, tile := range row {
			total += costs[tile] * (1 + r + 1000*c)
		}
	}

	return total

}

var dr = []int{-1, 0, 1, 0}
var dc = []int{0, 1, 0, -1}
var dirs = []int{U, R, D, L}

func isValid(grid [][]byte, r, c int, shape byte) bool {
	mask := shapes[shape]

	for i := 0; i < 4; i++ {
		nr := r + dr[i]
		nc := c + dc[i]

		connects := mask&dirs[i] != 0

		if nr < 0 || nr >= len(grid) ||
			nc < 0 || nc >= len(grid[0]) {
			if connects {
				return false
			}
			continue
		}

		neighbor := grid[nr][nc]

		if neighbor == '.' {
			continue
		}

		opposite := dirs[(i+2)%4]
		connectsBack := shapes[neighbor]&opposite != 0

		if connects != connectsBack {
			return false
		}
	}

	return true
}

func repair(grid [][]byte) {
	changed := true

	for changed {
		changed = false

		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}

				var candidates []byte

				for _, shape := range []byte("|-F7LJ") {
					if isValid(grid, r, c, shape) {
						candidates = append(candidates, shape)
					}
				}

				if len(candidates) == 1 {
					grid[r][c] = candidates[0]
					changed = true
				}
			}
		}
	}
}

func day09Part2(lines []string) int {
	grid := make([][]byte, len(lines))

	for i, line := range lines {
		grid[i] = []byte(line)
	}

	repair(grid)

	totalPipes := 0

	for _, row := range grid {
		for _, tile := range row {
			if tile != '#' {
				totalPipes++
			}
		}
	}

	if !solve(grid, totalPipes) {
		return -1
	}

	total := 0

	for r, row := range grid {
		for c, tile := range row {
			total += costs[tile] * (1 + r + 1000*c)
		}
	}

	return total
}

func solve(grid [][]byte, total int) bool {
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '.' {

				for _, shape := range []byte("|-F7LJ") {
					if !isValid(grid, r, c, shape) {
						continue
					}
					grid[r][c] = shape

					if !hasPrematureLoop(grid, r, c, total) {
						if solve(grid, total) {
							return true
						}
					}

					grid[r][c] = '.'

				}

				return false
			}
		}
	}

	return isSingleLoop(grid)
}

func isSingleLoop(grid [][]byte) bool {
	visited := make(map[[2]int]bool)
	total := 0

	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '#' {
				continue
			}

			total++

			if len(visited) == 0 {
				dfs09(grid, r, c, visited)
			}
		}
	}

	return len(visited) == total
}

func dfs09(grid [][]byte, r, c int, visited map[[2]int]bool) {
	pos := [2]int{r, c}

	if visited[pos] {
		return
	}

	visited[pos] = true

	for i := 0; i < 4; i++ {
		if shapes[grid[r][c]]&dirs[i] != 0 {
			nr := r + dr[i]
			nc := c + dc[i]

			dfs09(grid, nr, nc, visited)
		}
	}
}

func hasPrematureLoop(grid [][]byte, r, c, total int) bool {
	visited := make(map[[2]int]bool)

	dfs09(grid, r, c, visited)

	for pos := range visited {
		if grid[pos[0]][pos[1]] == '.' {
			return false
		}
	}

	return len(visited) < total
}
