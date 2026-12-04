package main

import (
	"fmt"
	"strings"
)

func sum(numbers []int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func runDay04(lines []string) {
	fmt.Printf("Part 1: %d\n", day04Part1(lines))
	fmt.Printf("Part 2: %d\n", day04Part2(lines))
}

func day04Part1(lines []string) int {
	joined := strings.Join(lines, "")
	instructions := []int{}

	for k := 1; k <= len(joined); k++ {
		slots := make(map[int]string)
		fits := true

		for i, color := range joined {
			if color == '?' {
				continue
			}

			slot := i % k
			if previous, exists := slots[slot]; exists && previous != string(color) {
				fits = false
				break
			}
			slots[slot] = string(color)

		}
		if fits {
			instructions = append(instructions, k)
			break
		}
	}

	return sum(instructions)
}

func day04Part2(lines []string) int {
	instructions := []int{}

	for _, barcode := range lines {
		for k := 1; k <= len(barcode); k++ {
			slots := make(map[int]string)
			fits := true

			for i, color := range barcode {
				if color == '?' {
					continue
				}

				slot := i % k
				if previous, exists := slots[slot]; exists && previous != string(color) {
					fits = false
					break
				}
				slots[slot] = string(color)

			}
			if fits {
				instructions = append(instructions, k)
				break
			}
		}

	}
	return sum(instructions)
}
