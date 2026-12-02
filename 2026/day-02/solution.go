package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func parse(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}

func Part1(raw string) any {
	lines := parse(raw)

	// it is a map of color to its weight -> idx "roygbv"
	colWts := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	distance := 0
	curr := 0

	for _, line := range lines {
		for _, ch := range line {
			next, ok := colWts[ch]
			if !ok {
				continue
			}

			step := (next - curr + 6) % 6
			if step == 0 {
				step = 6
			}

			distance += step
			curr = next
		}
	}

	return distance
}

func Part2(raw string) any {
	lines := parse(raw)
	var counts [6]int
	total := 0

	for _, line := range lines {
		for _, ch := range line {
			switch ch {
			case 'r':
				counts[0]++
				total++
			case 'o':
				counts[1]++
				total++
			case 'y':
				counts[2]++
				total++
			case 'g':
				counts[3]++
				total++
			case 'b':
				counts[4]++
				total++
			case 'v':
				counts[5]++
				total++
			}
		}
	}

	if total == 0 {
		return 0
	}

	order := [6]int{0, 5, 4, 3, 2, 1}
	lastPos := 0
	for pos := 5; pos >= 0; pos-- {
		if counts[order[pos]] > 0 {
			lastPos = pos
			break
		}
	}

	return 6*total - lastPos
}

func main() {
	dir := fmt.Sprintf("day-%02d", 2)
	samplePath := filepath.Join(dir, "sample.txt")
	if b, err := os.ReadFile(samplePath); err == nil && strings.TrimSpace(string(b)) != "" {
		s := string(b)
		fmt.Println("Sample P1:", Part1(s))
		fmt.Println("Sample P2:", Part2(s))
	}

	inputPath := filepath.Join(dir, "input.txt")
	b, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}
	raw := string(b)
	fmt.Println("Part 1:", Part1(raw))
	fmt.Println("Part 2:", Part2(raw))
}
