package main

import "fmt"

func runDay02(lines []string) {
	order := []string{"r", "v", "b", "g", "y", "o"}
	dict := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	hashmap := map[string]int{"r": 0, "o": 0, "y": 0, "g": 0, "b": 0, "v": 0}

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
			hashmap[string(char)]++
		}
	}

	cost := 0
	prev = "r"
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

	fmt.Printf("Part 1: %d\n", total_distance)
	fmt.Printf("Part 2: %d\n", cost)
}
