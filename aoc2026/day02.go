package main

import "fmt"

func runDay02(lines []string) {
	dict := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	fmt.Printf("Part 1: %d\n", day02Part1(lines, dict))
	fmt.Printf("Part 2: %d\n", day02Part2(lines, dict))
}

func day02Part1(lines []string, dict map[string]int) int {
	total_distance := 0
	prev := "r"
	for _, line := range lines {
		for _, char := range line {
			distance := (dict[string(char)] - dict[prev] + 6) % 6
			if distance == 0 {
				distance = 6
			}
			total_distance += distance
			prev = string(char)
		}
	}
	return total_distance
}

func day02Part2(lines []string, dict map[string]int) int {
	order := []string{"r", "v", "b", "g", "y", "o"}
	hashmap := map[string]int{}
	for _, line := range lines {
		for _, char := range line {
			hashmap[string(char)]++
		}
	}

	cost := 0
	prev := "r"
	for _, i := range order {
		value := hashmap[i]
		if value != 0 {
			dist := (dict[i] - dict[prev] + 6) % 6
			if dist == 0 {
				dist = 6
			}
			cost += dist + 6*(value-1)
			prev = i
		}
	}

	return cost
}
