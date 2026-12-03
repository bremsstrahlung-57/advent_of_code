package main

import "fmt"

func runDay03(lines []string) {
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

	fmt.Print(squares / 4)
}
