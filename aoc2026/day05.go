package main

import (
	"fmt"
	"strconv"
	"strings"
)

func runDay05(lines []string) {
	day05Part1(lines)
	fmt.Printf("Part 1: %d\n", day05Part1(lines))
	fmt.Printf("Part 2: %d\n", day05Part2(lines))
}

func day05Part1(lines []string) int {
	buttons := strings.Fields(lines[0])

	for i, v := range buttons {
		buttons[i] = strings.Trim(v, "[]")
	}

	seen := make(map[int]bool)
	dfs(0, 0, buttons, seen)

	total := 0

	for value := range seen {
		total += value
	}

	return total
}

func day05Part2(lines []string) int {
	buttons := strings.Fields(lines[0])

	for i, v := range buttons {
		buttons[i] = strings.Trim(v, "[]")
	}

	seen := map[int]bool{0: true}
	bfs([]int{0}, buttons, seen)

	total := 0

	for value := range seen {
		total += value
	}

	return total

}

func applyButton(value int, button string) int {
	switch {
	case button == "oct":
		num, _ := strconv.Atoi(
			strconv.FormatInt(int64(value), 8),
		)
		return num

	case button == "bksp":
		return value / 10

	case strings.HasPrefix(button, "*"):
		num, _ := strconv.Atoi(button[1:])
		return value * num

	case strings.HasPrefix(button, "/"):
		num, _ := strconv.Atoi(button[1:])
		return value / num

	case strings.Contains(button, "->"):
		parts := strings.Split(button, "->")

		s := strings.ReplaceAll(
			strconv.Itoa(value),
			parts[0],
			parts[1],
		)

		num, _ := strconv.Atoi(s)
		return num

	default:
		num, _ := strconv.Atoi(
			strconv.Itoa(value) + button,
		)
		return num
	}
}

func dfs(value int, depth int, buttons []string, seen map[int]bool) {
	seen[value] = true

	if depth == 3 {
		return
	}

	for _, button := range buttons {
		newValue := applyButton(value, button)
		dfs(newValue, depth+1, buttons, seen)
	}
}

func bfs(currentLevel []int, buttons []string, seen map[int]bool) {
	if len(currentLevel) == 0 {
		return
	}

	var nextLevel []int

	for _, value := range currentLevel {
		for _, button := range buttons {
			newValue := applyButton(value, button)
			if newValue > 9999 {
				continue
			}

			if !seen[newValue] {
				seen[newValue] = true
				nextLevel = append(nextLevel, newValue)
			}
		}
	}

	bfs(nextLevel, buttons, seen)
}
