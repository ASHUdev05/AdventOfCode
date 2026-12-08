package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type PuzzleInput struct {
	Seed   string
	Start  int64
	Length int
}

func parse(raw string) PuzzleInput {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	lines := strings.Split(strings.TrimSpace(normalized), "\n")

	var res PuzzleInput
	for _, line := range lines {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Seed:"):
			res.Seed = strings.TrimSpace(strings.TrimPrefix(line, "Seed:"))
		case strings.HasPrefix(line, "Password start:"):
			val := strings.TrimSpace(strings.TrimPrefix(line, "Password start:"))
			res.Start, _ = strconv.ParseInt(val, 10, 64)
		case strings.HasPrefix(line, "Password length:"):
			val := strings.TrimSpace(strings.TrimPrefix(line, "Password length:"))
			res.Length, _ = strconv.Atoi(val)
		}
	}
	return res
}

func isqrt64(n int64) int64 {
	if n <= 0 {
		return 0
	}
	r := int64(math.Sqrt(float64(n)))
	for (r+1)*(r+1) <= n {
		r++
	}
	for r*r > n {
		r--
	}
	return r
}

// charAt1Based returns the byte at 1-based position pos in the extended string.
func charAt1Based(seed string, pos int64) byte {
	baseLen := int64(len(seed))
	if pos <= baseLen {
		return seed[pos-1]
	}

	d := pos - baseLen - 1
	disc := 1 + 8*d
	k := (1 + isqrt64(disc)) / 2
	prevLen := baseLen + k*(k-1)/2
	for pos > prevLen+k {
		k++
		prevLen = baseLen + k*(k-1)/2
	}

	j := pos - prevLen - 1
	srcIdx0 := (k - 1) + (k - 1 - j)
	return charAt1Based(seed, srcIdx0+1)
}

func passwordFrom(inp PuzzleInput, startOffset int64) string {
	var out strings.Builder
	out.Grow(inp.Length)
	startPos := inp.Start + startOffset
	for i := 0; i < inp.Length; i++ {
		out.WriteByte(charAt1Based(inp.Seed, startPos+int64(i)))
	}
	return out.String()
}

func Part1(raw string) any {
	inp := parse(raw)
	return passwordFrom(inp, 0)
}

func Part2(raw string) any {
	inp := parse(raw)
	return passwordFrom(inp, 100000000000000)
}

func main() {
	dir := fmt.Sprintf("day-%02d", 8)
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
