package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func runDay07(lines []string) {
	x, y := day07Part1(lines)
	fmt.Printf("Part 1: %d,%d\n", x, y)
	x1, y1 := day07Part2(lines)
	fmt.Printf("Part 2: %d,%d\n", x1, y1)
}

type Instruction struct {
	ID   string
	Type string
	X, Y int
	Ref1 string
	Ref2 string
}

type Coord struct {
	X, Y int
}

var instructions = make(map[string]Instruction)
var allInstructions []Instruction
var coords = make(map[string]Coord)

func day07Part1(lines []string) (int, int) {

	for _, line := range lines {
		location := strings.Fields(line)
		if len(location) == 4 {
			id := location[0]
			points := strings.Split(location[3], ",")
			x, _ := strconv.Atoi(points[0])
			y, _ := strconv.Atoi(points[1])

			coords[id] = Coord{X: x, Y: y}
			allInstructions = append(allInstructions, Instruction{
				ID: id, Type: "absolute", X: x, Y: y,
			})

		} else if len(location) == 5 {
			id := location[0]
			points := strings.Split(location[2], ",")
			dx, _ := strconv.Atoi(points[0])
			dy, _ := strconv.Atoi(points[1])
			from := location[4]

			inst := Instruction{
				ID: id, Type: "relative",
				X: dx, Y: dy, Ref1: from,
			}

			instructions[id] = inst
			allInstructions = append(allInstructions, inst)

		} else if len(location) == 6 {
			id := location[0]
			ref1 := location[3]
			ref2 := location[5]
			inst := Instruction{
				ID: id, Type: "midpoint",
				Ref1: ref1, Ref2: ref2,
			}

			instructions[id] = inst
			allInstructions = append(allInstructions, inst)

		} else {
			fmt.Printf("more than counted\n")
		}
	}

	shovel := resolve("SHOVEL")
	return shovel.X, shovel.Y
}

func resolve(id string) Coord {
	if coord, exists := coords[id]; exists {
		return coord
	}

	inst := instructions[id]
	switch inst.Type {
	case "relative":
		xyz := resolve(inst.Ref1)

		newX, newY := xyz.X+inst.X, xyz.Y+inst.Y
		coords[id] = Coord{X: newX, Y: newY}

	case "midpoint":
		ref1Coords := resolve(inst.Ref1)
		ref2Coords := resolve(inst.Ref2)

		newX := (ref1Coords.X + ref2Coords.X) / 2
		newY := (ref1Coords.Y + ref2Coords.Y) / 2

		coords[id] = Coord{X: newX, Y: newY}
	}

	return coords[id]
}

func day07Part2(lines []string) (int, int) {
	matrix, indices := buildMatrix()

	eliminate(matrix, len(indices))

	return extract(matrix, indices, "X")
}

func buildMatrix() ([][]float64, map[string]int) {
	indices := make(map[string]int)

	for _, inst := range allInstructions {
		for _, id := range []string{inst.ID, inst.Ref1, inst.Ref2} {
			if id == "" {
				continue
			}

			if _, exists := indices[id]; !exists {
				indices[id] = len(indices)
			}
		}
	}

	n := len(indices)
	matrix := make([][]float64, len(allInstructions))

	for i, inst := range allInstructions {
		row := make([]float64, n+2)

		switch inst.Type {
		case "absolute":
			row[indices[inst.ID]] = 1
			row[n] = float64(inst.X)
			row[n+1] = float64(inst.Y)

		case "relative":
			row[indices[inst.ID]] += 1
			row[indices[inst.Ref1]] -= 1
			row[n] = float64(inst.X)
			row[n+1] = float64(inst.Y)

		case "midpoint":
			row[indices[inst.ID]] += 2
			row[indices[inst.Ref1]] -= 1
			row[indices[inst.Ref2]] -= 1
		}

		matrix[i] = row
	}

	return matrix, indices
}

func eliminate(matrix [][]float64, n int) {
	const eps = 1e-9

	m := len(matrix)
	pivotRow := 0

	for col := 0; col < n && pivotRow < m; col++ {

		best := pivotRow

		for i := pivotRow + 1; i < m; i++ {
			if math.Abs(matrix[i][col]) >
				math.Abs(matrix[best][col]) {
				best = i
			}
		}

		if math.Abs(matrix[best][col]) < eps {
			continue
		}

		matrix[pivotRow], matrix[best] =
			matrix[best], matrix[pivotRow]

		divisor := matrix[pivotRow][col]

		for j := col; j < n+2; j++ {
			matrix[pivotRow][j] /= divisor
		}

		for i := 0; i < m; i++ {
			if i == pivotRow {
				continue
			}

			factor := matrix[i][col]

			if math.Abs(factor) < eps {
				continue
			}

			for j := col; j < n+2; j++ {
				matrix[i][j] -= factor * matrix[pivotRow][j]
			}
		}

		pivotRow++
	}
}

func extract(
	matrix [][]float64,
	indices map[string]int,
	target string,
) (int, int) {
	const eps = 1e-9

	n := len(indices)
	col := indices[target]

	for _, row := range matrix {
		if math.Abs(row[col]-1) > eps {
			continue
		}

		independent := true

		for j := 0; j < n; j++ {
			if j != col && math.Abs(row[j]) > eps {
				independent = false
				break
			}
		}

		if independent {
			return int(math.Round(row[n])),
				int(math.Round(row[n+1]))
		}
	}
	panic("Could not uniquely determine " + target)
}
