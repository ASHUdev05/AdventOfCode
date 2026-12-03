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

type point struct {
	r, c int
}

func Part1(raw string) any {
	lines := parse(raw)
	rows := len(lines)
	if rows == 0 {
		return 0
	}
	cols := len(lines[0])

	trees := make(map[point]struct{})
	for r, line := range lines {
		for c := 0; c < len(line); c++ {
			if line[c] == '#' {
				trees[point{r: r, c: c}] = struct{}{}
			}
		}
	}

	count := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if _, ok := trees[point{r: r, c: c}]; !ok {
				continue
			}
			maxD := min(rows-1-r, cols-1-c)
			for d := 1; d <= maxD; d++ {
				_, hasTopRight := trees[point{r: r, c: c + d}]
				_, hasBotLeft := trees[point{r: r + d, c: c}]
				_, hasBotRight := trees[point{r: r + d, c: c + d}]
				if hasTopRight && hasBotLeft && hasBotRight {
					count++
				}
			}
		}
	}

	return count
}

func Part2(raw string) any {
	lines := parse(raw)
	var trees []point
	treeSet := make(map[point]struct{})

	for r, line := range lines {
		for c := 0; c < len(line); c++ {
			if line[c] == '#' {
				p := point{r: r, c: c}
				trees = append(trees, p)
				treeSet[p] = struct{}{}
			}
		}
	}

	count4x := 0
	for i := 0; i < len(trees); i++ {
		p1 := trees[i]
		for j := 0; j < len(trees); j++ {
			if i == j {
				continue
			}
			p2 := trees[j]
			dr := p2.r - p1.r
			dc := p2.c - p1.c

			p3 := point{r: p2.r - dc, c: p2.c + dr}
			p4 := point{r: p1.r - dc, c: p1.c + dr}

			if _, ok3 := treeSet[p3]; ok3 {
				if _, ok4 := treeSet[p4]; ok4 {
					count4x++
				}
			}
		}
	}

	return count4x / 4
}

func main() {
	dir := fmt.Sprintf("day-%02d", 3)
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
