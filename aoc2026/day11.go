package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func runDay11(lines []string) {
	fmt.Printf("Part 1: %d\n", day11Part1(lines))
	fmt.Printf("Part 2: %d\n", day11Part2(lines))
}

var acc = 2026

func day11Part1(lines []string) int {
	for _, j := range lines {
		frt := strings.Fields(j)
		if len(frt) == 5 {
			acc = add_subtract_operation(frt)
		} else if len(frt) == 9 {
			acc = check_condition(frt)
		}
	}
	return acc
}

func add_subtract_operation(operation []string) int {
	num := 0

	if operation[3] == "+" {
		num, _ = strconv.Atoi(operation[4])
		return acc + num
	}

	num, _ = strconv.Atoi(operation[2])
	return num - acc
}

func check_condition(condition []string) int {
	cond, _ := strconv.Atoi(condition[8])

	if condition[7] == ">" {
		if acc > cond {
			return add_subtract_operation(condition[0:5])
		}
	} else {
		if acc < cond {
			return add_subtract_operation(condition[0:5])
		}
	}

	return acc
}

type Interval struct {
	Low  int
	High int
}

func day11Part2(lines []string) int {
	possible := []Interval{{2026, 2026}}

	for i := len(lines) - 1; i >= 0; i-- {
		f := strings.Fields(lines[i])
		next := []Interval{}

		addition := f[3] == "+"
		num := 0

		if addition {
			num, _ = strconv.Atoi(f[4])
		} else {
			num, _ = strconv.Atoi(f[2])
		}

		for _, curr := range possible {
			prev := Interval{}

			if addition {
				prev = Interval{
					curr.Low - num,
					curr.High - num,
				}
			} else {
				prev = Interval{
					num - curr.High,
					num - curr.Low,
				}
			}

			if len(f) == 5 {
				next = append(next, prev)
				continue
			}

			cond, _ := strconv.Atoi(f[8])
			skipped := curr

			if f[7] == ">" {
				prev.Low = max(prev.Low, cond+1)
				skipped.High = min(skipped.High, cond)
			} else {
				prev.High = min(prev.High, cond-1)
				skipped.Low = max(skipped.Low, cond)
			}

			if prev.Low <= prev.High {
				next = append(next, prev)
			}

			if skipped.Low <= skipped.High {
				next = append(next, skipped)
			}
		}

		possible = mergeIntervals(next)
	}

	total := 0

	for _, interval := range possible {
		total += interval.High - interval.Low + 1
	}

	return total
}

func mergeIntervals(intervals []Interval) []Interval {
	if len(intervals) == 0 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].Low < intervals[j].Low
	})

	merged := []Interval{intervals[0]}

	for _, curr := range intervals[1:] {
		last := &merged[len(merged)-1]

		if curr.Low <= last.High+1 {
			last.High = max(last.High, curr.High)
		} else {
			merged = append(merged, curr)
		}
	}

	return merged
}
