package main

import (
	"fmt"
	"os"
	"path/filepath"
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

type buttonKind int

const (
	btnAppend buttonKind = iota
	btnMul
	btnDiv
	btnReplace
	btnOct
	btnBksp
)

type button struct {
	kind buttonKind
	a    int
	b    int
}

func parseButtons(raw string) []button {
	var buttons []button
	rest := strings.TrimSpace(raw)
	for len(rest) > 0 {
		start := strings.IndexByte(rest, '[')
		end := strings.IndexByte(rest, ']')
		if start == -1 || end == -1 || end <= start {
			break
		}
		tok := strings.TrimSpace(rest[start+1 : end])
		rest = rest[end+1:]

		switch {
		case tok == "oct":
			buttons = append(buttons, button{kind: btnOct})
		case tok == "bksp":
			buttons = append(buttons, button{kind: btnBksp})
		case strings.HasPrefix(tok, "*"):
			a, _ := strconv.Atoi(strings.TrimSpace(tok[1:]))
			buttons = append(buttons, button{kind: btnMul, a: a})
		case strings.HasPrefix(tok, "/"):
			a, _ := strconv.Atoi(strings.TrimSpace(tok[1:]))
			buttons = append(buttons, button{kind: btnDiv, a: a})
		case strings.Contains(tok, "->"):
			parts := strings.SplitN(tok, "->", 2)
			a, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			b, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			buttons = append(buttons, button{kind: btnReplace, a: a, b: b})
		default:
			a, _ := strconv.Atoi(tok)
			buttons = append(buttons, button{kind: btnAppend, a: a})
		}
	}
	return buttons
}

func press(val int, b button) int {
	switch b.kind {
	case btnAppend:
		next, _ := strconv.Atoi(strconv.Itoa(val) + strconv.Itoa(b.a))
		return next
	case btnMul:
		return val * b.a
	case btnDiv:
		if b.a == 0 {
			return val
		}
		return val / b.a
	case btnReplace:
		s := strings.ReplaceAll(strconv.Itoa(val), strconv.Itoa(b.a), strconv.Itoa(b.b))
		next, _ := strconv.Atoi(s)
		return next
	case btnOct:
		octStr := strconv.FormatInt(int64(val), 8)
		next, _ := strconv.Atoi(octStr)
		return next
	case btnBksp:
		return val / 10
	default:
		return val
	}
}

func Part1(raw string) any {
	buttons := parseButtons(raw)

	visited := map[int]bool{0: true}
	frontier := []int{0}

	for step := 0; step < 3; step++ {
		var nextFrontier []int
		for _, cur := range frontier {
			for _, b := range buttons {
				nxt := press(cur, b)
				if !visited[nxt] {
					visited[nxt] = true
					nextFrontier = append(nextFrontier, nxt)
				}
			}
		}
		frontier = nextFrontier
	}

	sum := 0
	for v := range visited {
		sum += v
	}
	return sum
}

func pressBounded(val int, b button) int {
	next := press(val, b)
	if next < 0 || next > 9999 {
		return val
	}
	return next
}

func Part2(raw string) any {
	buttons := parseButtons(raw)

	visited := map[int]bool{0: true}
	frontier := []int{0}

	for len(frontier) > 0 {
		var nextFrontier []int
		for _, cur := range frontier {
			for _, b := range buttons {
				nxt := pressBounded(cur, b)
				if !visited[nxt] {
					visited[nxt] = true
					nextFrontier = append(nextFrontier, nxt)
				}
			}
		}
		frontier = nextFrontier
	}

	sum := 0
	for v := range visited {
		sum += v
	}
	return sum
}

func main() {
	dir := fmt.Sprintf("day-%02d", 5)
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
