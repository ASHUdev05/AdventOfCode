package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Point struct {
	R, C int
}

func parse(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}

func buildGraph(lines []string) map[int][]int {
	adj := make(map[int][]int)
	addEdge := func(u, v int) {
		for _, existing := range adj[u] {
			if existing == v {
				return
			}
		}
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "-")
		u, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			continue
		}
		for _, right := range strings.Split(parts[1], ",") {
			v, err := strconv.Atoi(strings.TrimSpace(right))
			if err != nil {
				continue
			}
			addEdge(u, v)
		}
	}
	return adj
}

func bfs(adj map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, next := range adj[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}
	return dist
}

func Part1(raw string) any {
	adj := buildGraph(parse(raw))
	if len(adj) == 0 {
		return nil
	}

	n := int(math.Round(math.Sqrt(float64(len(adj)))))
	targetDist := n - 1

	var corners []int
	for node, neighbors := range adj {
		if len(neighbors) == 2 {
			corners = append(corners, node)
		}
	}

	centerHits := make(map[int]int)
	for _, corner := range corners {
		for node, d := range bfs(adj, corner) {
			if d == targetDist {
				centerHits[node]++
			}
		}
	}

	for node, count := range centerHits {
		if count == 4 {
			return node
		}
	}
	return -1
}

// reconstructGrid places every node onto canonical [0..N-1] x [0..N-1] coordinates.
func reconstructGrid(adj map[int][]int) map[int]Point {
	n := int(math.Round(math.Sqrt(float64(len(adj)))))
	pos := make(map[int]Point, len(adj))
	grid := make(map[Point]int, len(adj))

	place := func(id int, p Point) {
		pos[id] = p
		grid[p] = id
	}

	// Find any corner (degree 2) as (0, 0)
	start := -1
	for id, nb := range adj {
		if len(nb) == 2 {
			start = id
			break
		}
	}
	place(start, Point{0, 0})

	// Walk the top boundary (row 0) from (0, 0) using boundary nodes (degree <= 3)
	curr := start
	prev := -1
	for c := 1; c < n; c++ {
		for _, nb := range adj[curr] {
			if nb != prev && len(adj[nb]) <= 3 {
				place(nb, Point{0, c})
				prev = curr
				curr = nb
				break
			}
		}
	}

	// Fill subsequent rows (1..n-1) by finding the unique unplaced neighbor of (r-1, c)
	for r := 1; r < n; r++ {
		for c := 0; c < n; c++ {
			aboveID := grid[Point{r - 1, c}]
			for _, nb := range adj[aboveID] {
				if _, placed := pos[nb]; !placed {
					place(nb, Point{r, c})
					break
				}
			}
		}
	}

	return pos
}

// solveTransform solves for (x, y) = M * (r, c) + t using 3 non-collinear anchor points.
func solveTransform(p1, p2, p3 Point, t1, t2, t3 Point) func(Point) Point {
	det := float64(p1.R*(p2.C-p3.C) - p1.C*(p2.R-p3.R) + (p2.R*p3.C - p3.R*p2.C))

	solveAxis := func(v1, v2, v3 int) (int, int, int) {
		a := float64(v1*(p2.C-p3.C)-p1.C*(v2-v3)+(v2*p3.C-v3*p2.C)) / det
		b := float64(p1.R*(v2-v3)-v1*(p2.R-p3.R)+(p2.R*v3-p3.R*v2)) / det
		tx := float64(p1.R*(p2.C*v3-p3.C*v2)-p1.C*(p2.R*v3-p3.R*v2)+v1*(p2.R*p3.C-p3.R*p2.C)) / det
		return int(math.Round(a)), int(math.Round(b)), int(math.Round(tx))
	}

	a, b, tx := solveAxis(t1.R, t2.R, t3.R)
	d, e, ty := solveAxis(t1.C, t2.C, t3.C)

	return func(p Point) Point {
		return Point{
			R: a*p.R + b*p.C + tx,
			C: d*p.R + e*p.C + ty,
		}
	}
}

func solvePart2(raw string, t1, t2, t3 Point, queryID int) string {
	adj := buildGraph(parse(raw))
	pos := reconstructGrid(adj)
	transform := solveTransform(pos[1], pos[2], pos[3], t1, t2, t3)
	ans := transform(pos[queryID])
	return fmt.Sprintf("%d,%d", ans.R, ans.C)
}

func Part2(raw string) any {
	return solvePart2(raw, Point{47, 30}, Point{29, 59}, Point{56, 35}, 2026)
}

func main() {
	dir := fmt.Sprintf("day-%02d", 6)
	samplePath := filepath.Join(dir, "sample.txt")
	if b, err := os.ReadFile(samplePath); err == nil && strings.TrimSpace(string(b)) != "" {
		s := string(b)
		fmt.Println("Sample P1:", Part1(s))
		fmt.Println("Sample P2 (ID 7):", solvePart2(s, Point{11, 20}, Point{10, 22}, Point{12, 20}, 7))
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
