package main

import "fmt"

func runDay03(lines []string) {
	fmt.Printf("Part 1: %d\n", day03Part1(lines))
	fmt.Printf("Part 2: %d\n", day03Part2(lines))
}

func day03Part1(lines []string) int {
	var matrix [][]string

	for _, r := range lines {
		row := []string{}
		for _, c := range r {
			row = append(row, string(c))
		}
		matrix = append(matrix, row)

	}
	rows, cols := len(matrix), len(matrix[0])
	squares := 0

	valid := func(x, y int) bool {
		return x >= 0 && x < rows &&
			y >= 0 && y < cols &&
			matrix[x][y] == "#"
	}

	for x := range rows {
		for y := range cols {
			if matrix[x][y] != "#" {
				continue
			}

			for i := range rows {
				for j := range cols {
					if matrix[i][j] != "#" ||
						(x == i && y == j) {
						continue
					}

					dx, dy := i-x, j-y

					if valid(x+dy, y-dx) &&
						valid(i+dy, j-dx) {
						squares++
					}
				}
			}
		}
	}

	return squares / 4
}

func day03Part2(lines []string) int {
	return day03Part1(lines)
}
