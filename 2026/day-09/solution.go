package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type dir uint8

const (
	dirUp dir = 1 << iota
	dirDown
	dirLeft
	dirRight
)

type shapeInfo struct {
	ch   byte
	dirs dir
	cost int64
}

var shapes = []shapeInfo{
	{ch: '|', dirs: dirUp | dirDown, cost: 2},
	{ch: '-', dirs: dirLeft | dirRight, cost: 3},
	{ch: 'F', dirs: dirDown | dirRight, cost: 5},
	{ch: '7', dirs: dirDown | dirLeft, cost: 7},
	{ch: 'L', dirs: dirUp | dirRight, cost: 11},
	{ch: 'J', dirs: dirUp | dirLeft, cost: 13},
}

func shapeDirs(ch byte) (dir, bool) {
	for _, s := range shapes {
		if s.ch == ch {
			return s.dirs, true
		}
	}
	return 0, false
}

func shapeCost(ch byte) (int64, bool) {
	for _, s := range shapes {
		if s.ch == ch {
			return s.cost, true
		}
	}
	return 0, false
}

func parse(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}

func cloneGrid(grid [][]byte) [][]byte {
	cp := make([][]byte, len(grid))
	for r := range grid {
		cp[r] = make([]byte, len(grid[r]))
		copy(cp[r], grid[r])
	}
	return cp
}

func scoreGrid(grid [][]byte) int64 {
	var total int64
	for r := range grid {
		for c := range grid[r] {
			if cost, ok := shapeCost(grid[r][c]); ok {
				posFactor := int64(1 + r + 1000*c)
				total += cost * posFactor
			}
		}
	}
	return total
}

// validCandidates computes the allowed shapes for cell (r, c) given current neighbors.
func validCandidates(grid [][]byte, r, c int) []byte {
	rows := len(grid)
	cols := len(grid[r])

	var forced dir
	var impossible dir

	// Up
	if r == 0 || c >= len(grid[r-1]) || grid[r-1][c] == '#' {
		impossible |= dirUp
	} else if nDirs, ok := shapeDirs(grid[r-1][c]); ok {
		if nDirs&dirDown != 0 {
			forced |= dirUp
		} else {
			impossible |= dirUp
		}
	}

	// Down
	if r == rows-1 || c >= len(grid[r+1]) || grid[r+1][c] == '#' {
		impossible |= dirDown
	} else if nDirs, ok := shapeDirs(grid[r+1][c]); ok {
		if nDirs&dirUp != 0 {
			forced |= dirDown
		} else {
			impossible |= dirDown
		}
	}

	// Left
	if c == 0 || grid[r][c-1] == '#' {
		impossible |= dirLeft
	} else if nDirs, ok := shapeDirs(grid[r][c-1]); ok {
		if nDirs&dirRight != 0 {
			forced |= dirLeft
		} else {
			impossible |= dirLeft
		}
	}

	// Right
	if c == cols-1 || grid[r][c+1] == '#' {
		impossible |= dirRight
	} else if nDirs, ok := shapeDirs(grid[r][c+1]); ok {
		if nDirs&dirLeft != 0 {
			forced |= dirRight
		} else {
			impossible |= dirRight
		}
	}

	var out []byte
	for _, s := range shapes {
		if (s.dirs&forced) == forced && (s.dirs&impossible) == 0 {
			out = append(out, s.ch)
		}
	}
	return out
}

// propagate iteratively fills any '.' with a single valid shape.
// Returns false if any '.' has 0 valid shapes (contradiction).
func propagate(grid [][]byte) bool {
	for {
		changed := false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}
				cands := validCandidates(grid, r, c)
				if len(cands) == 0 {
					return false
				}
				if len(cands) == 1 {
					grid[r][c] = cands[0]
					changed = true
				}
			}
		}
		if !changed {
			return true
		}
	}
}

func stepNeighbor(r, c int, d dir) (int, int, dir) {
	switch d {
	case dirUp:
		return r - 1, c, dirDown
	case dirDown:
		return r + 1, c, dirUp
	case dirLeft:
		return r, c - 1, dirRight
	default:
		return r, c + 1, dirLeft
	}
}

// hasPrematureSubloop checks if any closed cycle exists among assigned tiles
// that does not include all trace tiles on the board.
func hasPrematureSubloop(grid [][]byte, totalTraceTiles int) bool {
	rows := len(grid)
	visited := make([][]bool, rows)
	for r := range grid {
		visited[r] = make([]bool, len(grid[r]))
	}

	for sr := range grid {
		for sc := range grid[sr] {
			if visited[sr][sc] || grid[sr][sc] == '#' || grid[sr][sc] == '.' {
				continue
			}

			// Walk from (sr, sc)
			d0, _ := shapeDirs(grid[sr][sc])
			// Pick one of the two directions
			var curDir dir
			for _, candidate := range []dir{dirUp, dirDown, dirLeft, dirRight} {
				if d0&candidate != 0 {
					curDir = candidate
					break
				}
			}

			r, c := sr, sc
			steps := 0
			closed := false

			for {
				visited[r][c] = true
				steps++
				nr, nc, cameFrom := stepNeighbor(r, c, curDir)
				if nr < 0 || nr >= rows || nc < 0 || nc >= len(grid[nr]) {
					break
				}
				ch := grid[nr][nc]
				if ch == '#' || ch == '.' {
					break
				}
				nd, ok := shapeDirs(ch)
				if !ok || (nd&cameFrom) == 0 {
					return true // Invalid connection
				}
				if nr == sr && nc == sc {
					closed = true
					break
				}
				// Next direction is the other bit in nd
				curDir = nd &^ cameFrom
				r, c = nr, nc
			}

			if closed && steps < totalTraceTiles {
				return true
			}
		}
	}
	return false
}

func solveSingleLoop(grid [][]byte, totalTraceTiles int) ([][]byte, bool) {
	if !propagate(grid) {
		return nil, false
	}
	if hasPrematureSubloop(grid, totalTraceTiles) {
		return nil, false
	}

	// Find unresolved cell with Minimum Remaining Values (MRV)
	bestR, bestC := -1, -1
	var bestCands []byte

	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != '.' {
				continue
			}
			cands := validCandidates(grid, r, c)
			if len(cands) == 0 {
				return nil, false
			}
			if bestR == -1 || len(cands) < len(bestCands) {
				bestR, bestC = r, c
				bestCands = cands
				if len(bestCands) == 2 {
					break
				}
			}
		}
		if bestR != -1 && len(bestCands) == 2 {
			break
		}
	}

	// All cells resolved: verify full single closed loop
	if bestR == -1 {
		if totalTraceTiles == 0 {
			return grid, true
		}
		// Find first trace tile
		sr, sc := -1, -1
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '#' {
					sr, sc = r, c
					break
				}
			}
			if sr != -1 {
				break
			}
		}

		d0, ok := shapeDirs(grid[sr][sc])
		if !ok {
			return nil, false
		}
		var curDir dir
		for _, candidate := range []dir{dirUp, dirDown, dirLeft, dirRight} {
			if d0&candidate != 0 {
				curDir = candidate
				break
			}
		}

		r, c := sr, sc
		steps := 0
		for {
			steps++
			nr, nc, cameFrom := stepNeighbor(r, c, curDir)
			if nr < 0 || nr >= len(grid) || nc < 0 || nc >= len(grid[nr]) {
				return nil, false
			}
			nd, ok := shapeDirs(grid[nr][nc])
			if !ok || (nd&cameFrom) == 0 {
				return nil, false
			}
			if nr == sr && nc == sc {
				if steps == totalTraceTiles {
					return grid, true
				}
				return nil, false
			}
			if steps > totalTraceTiles {
				return nil, false
			}
			curDir = nd &^ cameFrom
			r, c = nr, nc
		}
	}

	// Branch on candidates for (bestR, bestC)
	for _, cand := range bestCands {
		nextGrid := cloneGrid(grid)
		nextGrid[bestR][bestC] = cand
		if solved, ok := solveSingleLoop(nextGrid, totalTraceTiles); ok {
			return solved, true
		}
	}

	return nil, false
}

func Part1(raw string) any {
	lines := parse(raw)
	if len(lines) == 0 {
		return int64(0)
	}
	grid := make([][]byte, len(lines))
	for r, line := range lines {
		grid[r] = []byte(line)
	}
	propagate(grid)
	return scoreGrid(grid)
}

func Part2(raw string) any {
	lines := parse(raw)
	if len(lines) == 0 {
		return int64(0)
	}
	grid := make([][]byte, len(lines))
	totalTraceTiles := 0
	for r, line := range lines {
		grid[r] = []byte(line)
		for c := range grid[r] {
			if grid[r][c] != '#' {
				totalTraceTiles++
			}
		}
	}

	solved, ok := solveSingleLoop(grid, totalTraceTiles)
	if !ok {
		panic("no valid single-loop repair found")
	}
	return scoreGrid(solved)
}

func main() {
	dir := fmt.Sprintf("day-%02d", 9)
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
