package main

import (
	"fmt"
	"strconv"
	"strings"
)

func runDay08(lines []string) {
	fmt.Printf("Part 1: %s\n", day08Part1(lines))
	fmt.Printf("Part 2: %s\n", day08Part2(lines))
}

var seed = ""
var passwordStart = 0
var passwordLength = 0

func day08Part1(lines []string) string {
	for _, j := range lines {
		x := (strings.Fields(j))
		for y := range len(x) {
			switch x[y] {
			case "Seed:":
				seed = x[y+1]
			case "start:":
				passwordStart, _ = strconv.Atoi(x[y+1])
			case "length:":
				passwordLength, _ = strconv.Atoi(x[y+1])
			}
		}
	}

	curr := 0
	sliceLength := 1

	for len(seed) < (passwordStart + passwordLength + 1) {
		slice := seed[curr : curr+sliceLength]
		for i := len(slice) - 1; i >= 0; i-- {
			seed += string(slice[i])
		}
		sliceLength += 1
		curr += 1
	}

	return seed[passwordStart-1 : passwordStart-1+passwordLength]
}

func day08Part2(lines []string) string {
	for _, j := range lines {
		x := (strings.Fields(j))
		for y := range len(x) {
			switch x[y] {
			case "Seed:":
				seed = x[y+1]
			case "start:":
				passwordStart, _ = strconv.Atoi(x[y+1])
				passwordStart += 100000000000000
			case "length:":
				passwordLength, _ = strconv.Atoi(x[y+1])
			}
		}
	}

	password := make([]byte, passwordLength)

	for i := range password {
		password[i] = getCharAt(int64(passwordStart) - 1 + int64(i))
	}

	return string(password)
}

func getCharAt(index int64) byte {
	for index >= int64(len(seed)) {
		n := findIteration(index)
		lastIndex := 2*n - 2
		offset := index - length(n-1)
		originalIndex := lastIndex - offset

		index = originalIndex
	}

	return seed[index]
}

func length(n int64) int64 {
	return int64(len(seed)) + n*(n+1)/2
}

func findIteration(index int64) int64 {
	low, high := int64(1), int64(1)

	for length(high) <= index {
		high *= 2
	}

	for low < high {
		mid := low + (high-low)/2

		if length(mid) > index {
			high = mid
		} else {
			low = mid + 1
		}
	}

	return low
}
