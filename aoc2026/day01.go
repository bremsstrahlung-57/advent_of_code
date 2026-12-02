package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func runDay01(lines []string) {
	ids := map[string]int{}

	for _, val := range lines {
		if _, ok := ids[val]; ok {
			ids[val] += 1
		} else {
			ids[val] = 1
		}

	}

	sortedKeys := slices.SortedFunc(maps.Keys(ids), func(a, b string) int {
			return cmp.Compare(ids[a], ids[b])
		})

	most_common_sum := 1
	for _, v := range sortedKeys[(len(ids) - 3):]{
		num, _ := strconv.Atoi(v)
		most_common_sum = most_common_sum * num
	}
	fmt.Printf("most_common_sum: %d\n", most_common_sum)

	least_common_sum := 1
	for _, v := range sortedKeys[:3]{
		num, _ := strconv.Atoi(v)
		least_common_sum = least_common_sum * num
	}
	fmt.Printf("least_common_sum: %d\n", least_common_sum)



}
