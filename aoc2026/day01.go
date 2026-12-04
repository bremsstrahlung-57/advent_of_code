package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func runDay01(lines []string) {
	sortedKeys := sortedDay01IDs(lines)
	fmt.Printf("Part 1: %d\n", day01Part1(sortedKeys))
	fmt.Printf("Part 2: %d\n", day01Part2(sortedKeys))
}

func sortedDay01IDs(lines []string) []string {
	ids := map[string]int{}

	for _, val := range lines {
		if _, ok := ids[val]; ok {
			ids[val] += 1
		} else {
			ids[val] = 1
		}
	}

	return slices.SortedFunc(maps.Keys(ids), func(a, b string) int {
		return cmp.Compare(ids[a], ids[b])
	})
}

func day01Part1(sortedKeys []string) int {
	most_common_sum := 1
	for _, v := range sortedKeys[len(sortedKeys)-3:] {
		num, _ := strconv.Atoi(v)
		most_common_sum = most_common_sum * num
	}
	return most_common_sum
}

func day01Part2(sortedKeys []string) int {
	least_common_sum := 1
	for _, v := range sortedKeys[:3] {
		num, _ := strconv.Atoi(v)
		least_common_sum = least_common_sum * num
	}
	return least_common_sum
}
