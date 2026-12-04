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
	total := 0

	for _, line := range lines {
		total += minInstructions(line)
	}

	return total
}

func minInstructions(s string) int {
	n := len(s)
	for p := 1; p <= n; p++ {
		if isValidPeriod(s, p) {
			return p
		}
	}
	return n
}

func isValidPeriod(s string, p int) bool {
	for offset := 0; offset < p; offset++ {
		var expected byte
		for i := offset; i < len(s); i += p {
			if s[i] == '?' {
				continue
			}
			if expected == 0 {
				expected = s[i]
			} else if s[i] != expected {
				return false
			}
		}
	}
	return true
}

func Part2(raw string) any {
	lines := parse(raw)
	combined := strings.Join(lines, "")
	return minInstructions(combined)
}

func main() {
	dir := fmt.Sprintf("day-%02d", 4)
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
