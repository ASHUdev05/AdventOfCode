package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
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

	// find the three most occuring numbers in the lines and return their product
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range counts {
		ss = append(ss, kv{k, v})
	}

	// sort by value
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	if len(ss) < 3 {
		return 0
	}

	a, _ := strconv.Atoi(ss[0].Key)
	b, _ := strconv.Atoi(ss[1].Key)
	c, _ := strconv.Atoi(ss[2].Key)

	return a * b * c
}

func Part2(raw string) any {
	lines := parse(raw)

	// find the three most occuring numbers in the lines and return their product
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range counts {
		ss = append(ss, kv{k, v})
	}

	// sort by value
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	if len(ss) < 3 {
		return 0
	}

	a, _ := strconv.Atoi(ss[0].Key)
	b, _ := strconv.Atoi(ss[1].Key)
	c, _ := strconv.Atoi(ss[2].Key)

	return a * b * c
}

func main() {
	dir := fmt.Sprintf("day-%02d", 1)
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
