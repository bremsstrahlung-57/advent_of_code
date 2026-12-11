package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	day := flag.Int("day", 1, "puzzle day")

	sample := flag.Bool("sample", false, "read the local sample instead of the personal input")
	flag.Parse()

	if err := run(*day, *sample); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(day int, sample bool) error {
	if day < 1 || day > 25 {
		return fmt.Errorf("day must be between 1 and 25")
	}
	var runDay func([]string)
	switch day {
	case 1:
		runDay = runDay01
	case 2:
		runDay = runDay02
	case 3:
		runDay = runDay03
	case 4:
		runDay = runDay04
	case 5:
		runDay = runDay05
	case 6:
		runDay = runDay06
	case 7:
		runDay = runDay07
	case 8:
		runDay = runDay08
	case 9:
		runDay = runDay09
	case 10:
		runDay = runDay10
	case 11:
		runDay = runDay11
	case 12:
		runDay = runDay12
	default:
		return fmt.Errorf("no solution starter registered for day %d yet", day)
	}

	name := fmt.Sprintf("day%02d.txt", day)
	if sample {
		name = fmt.Sprintf("day%02d_sample.txt", day)
	}
	path := filepath.Join("inputs", name)
	lines, err := readLines(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("input file not found; save your input to %s", path)
	}
	if err != nil {
		return err
	}
	runDay(lines)
	return nil
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return lines, nil
}
