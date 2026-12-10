package main

import (
	"container/heap"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type point struct {
	r, c int
}

type region struct {
	grid     []string
	robots   []point
	shelters []point
}

type stateKey [4]uint64

func parse(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}

func parseRegions(lines []string) []region {
	var regions []region
	var cur []string

	flush := func() {
		if len(cur) == 0 {
			return
		}
		var reg region
		reg.grid = append([]string(nil), cur...)
		for r, row := range reg.grid {
			for c := 0; c < len(row); c++ {
				switch row[c] {
				case '@':
					reg.robots = append(reg.robots, point{r, c})
				case 'S':
					reg.shelters = append(reg.shelters, point{r, c})
				}
			}
		}
		regions = append(regions, reg)
		cur = cur[:0]
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
		} else {
			cur = append(cur, line)
		}
	}
	flush()
	return regions
}

func bfsDistFromPoint(grid []string, start point) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	const inf = int(1e9)
	dist := make([][]int, rows)
	for r := 0; r < rows; r++ {
		dist[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			dist[r][c] = inf
		}
	}

	dist[start.r][start.c] = 0
	queue := make([]point, 0, 64)
	queue = append(queue, start)
	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		nd := dist[u.r][u.c] + 1
		for _, d := range dirs {
			v := point{u.r + d.r, u.c + d.c}
			if v.r < 0 || v.r >= rows || v.c < 0 || v.c >= cols {
				continue
			}
			if grid[v.r][v.c] == '#' {
				continue
			}
			if dist[v.r][v.c] > nd {
				dist[v.r][v.c] = nd
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func bfsDistToAnyShelter(grid []string, shelters []point) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	const inf = int(1e9)
	dist := make([][]int, rows)
	for r := 0; r < rows; r++ {
		dist[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			dist[r][c] = inf
		}
	}

	queue := make([]point, 0, len(shelters)+16)
	for _, s := range shelters {
		dist[s.r][s.c] = 0
		queue = append(queue, s)
	}

	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		nd := dist[u.r][u.c] + 1
		for _, d := range dirs {
			v := point{u.r + d.r, u.c + d.c}
			if v.r < 0 || v.r >= rows || v.c < 0 || v.c >= cols {
				continue
			}
			if grid[v.r][v.c] == '#' {
				continue
			}
			if dist[v.r][v.c] > nd {
				dist[v.r][v.c] = nd
				queue = append(queue, v)
			}
		}
	}
	return dist
}

func sortPoints(pos []point) {
	for i := 1; i < len(pos); i++ {
		key := pos[i]
		j := i - 1
		for j >= 0 && (pos[j].r > key.r || (pos[j].r == key.r && pos[j].c > key.c)) {
			pos[j+1] = pos[j]
			j--
		}
		pos[j+1] = key
	}
}

func encodeKey(pos []point) stateKey {
	var k stateKey
	for i, p := range pos {
		if i >= 16 {
			break
		}
		word := i / 4
		shift := uint((i % 4) * 16)
		val := uint64(p.r&0xff) | (uint64(p.c&0xff) << 8)
		k[word] |= val << shift
	}
	return k
}

type matcher struct {
	n, m   int
	dist   [][][]int
	dp     []int
	nextDP []int
}

func newMatcher(shelterDistMaps [][][]int, n int) *matcher {
	m := len(shelterDistMaps)
	sz := 0
	if m > 0 && m <= 20 {
		sz = 1 << m
	}
	return &matcher{
		n:      n,
		m:      m,
		dist:   shelterDistMaps,
		dp:     make([]int, sz),
		nextDP: make([]int, sz),
	}
}

func (mt *matcher) minCost(pos []point) int {
	const inf = int(1e9)
	if mt.m < mt.n {
		return inf
	}

	if mt.m <= 20 {
		fullMask := 1 << mt.m
		for mask := 0; mask < fullMask; mask++ {
			mt.dp[mask] = inf
		}
		mt.dp[0] = 0

		for i := 0; i < mt.n; i++ {
			p := pos[i]
			for mask := 0; mask < fullMask; mask++ {
				mt.nextDP[mask] = inf
			}
			for mask := 0; mask < fullMask; mask++ {
				cur := mt.dp[mask]
				if cur >= inf {
					continue
				}
				for j := 0; j < mt.m; j++ {
					if (mask & (1 << j)) != 0 {
						continue
					}
					d := mt.dist[j][p.r][p.c]
					if d >= inf {
						continue
					}
					nmask := mask | (1 << j)
					if cand := cur + d; cand < mt.nextDP[nmask] {
						mt.nextDP[nmask] = cand
					}
				}
			}
			mt.dp, mt.nextDP = mt.nextDP, mt.dp
		}

		best := inf
		for mask := 0; mask < fullMask; mask++ {
			if mt.dp[mask] < best {
				best = mt.dp[mask]
			}
		}
		return best
	}

	total := 0
	for i := 0; i < mt.n; i++ {
		p := pos[i]
		bestD := inf
		for j := 0; j < mt.m; j++ {
			if d := mt.dist[j][p.r][p.c]; d < bestD {
				bestD = d
			}
		}
		if bestD >= inf {
			return inf
		}
		total += bestD
	}
	return total
}

type node struct {
	pos []point
	g   int
	h   int
	f   int
	idx int
}

type priorityQueue []*node

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	if pq[i].f != pq[j].f {
		return pq[i].f < pq[j].f
	}
	return pq[i].h < pq[j].h
}
func (pq priorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i]; pq[i].idx = i; pq[j].idx = j }
func (pq *priorityQueue) Push(x any) {
	n := x.(*node)
	n.idx = len(*pq)
	*pq = append(*pq, n)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.idx = -1
	*pq = old[:n-1]
	return item
}

func solveSubproblemP1(grid []string, robots []point, shelters []point) int {
	n := len(robots)
	if n == 0 {
		return 0
	}

	rows := len(grid)
	cols := len(grid[0])

	isShelter := make([][]bool, rows)
	occGrid := make([][]bool, rows)
	for r := 0; r < rows; r++ {
		isShelter[r] = make([]bool, cols)
		occGrid[r] = make([]bool, cols)
	}
	for _, s := range shelters {
		isShelter[s.r][s.c] = true
	}

	shelterDistMaps := make([][][]int, len(shelters))
	for i, s := range shelters {
		shelterDistMaps[i] = bfsDistFromPoint(grid, s)
	}

	mt := newMatcher(shelterDistMaps, n)

	isGoal := func(pos []point) bool {
		for i := 0; i < n; i++ {
			p := pos[i]
			if !isShelter[p.r][p.c] {
				return false
			}
			if i > 0 && pos[i-1] == p {
				return false
			}
		}
		return true
	}

	startPos := make([]point, n)
	copy(startPos, robots)
	sortPoints(startPos)
	h0 := mt.minCost(startPos)
	if h0 >= int(1e9) {
		return -1
	}

	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &node{
		pos: startPos,
		g:   0,
		h:   h0,
		f:   h0,
	})

	bestG := map[stateKey]int{encodeKey(startPos): 0}
	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	nextPosBuf := make([]point, n)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*node)
		curKey := encodeKey(cur.pos)
		if prev, ok := bestG[curKey]; ok && cur.g > prev {
			continue
		}
		if isGoal(cur.pos) {
			return cur.g
		}

		for _, p := range cur.pos {
			occGrid[p.r][p.c] = true
		}

		for rIdx := 0; rIdx < n; rIdx++ {
			u := cur.pos[rIdx]
			for _, d := range dirs {
				v := point{u.r + d.r, u.c + d.c}
				if v.r < 0 || v.r >= rows || v.c < 0 || v.c >= cols {
					continue
				}
				if grid[v.r][v.c] == '#' || occGrid[v.r][v.c] {
					continue
				}

				copy(nextPosBuf, cur.pos)
				nextPosBuf[rIdx] = v
				sortPoints(nextPosBuf)

				nextG := cur.g + 1
				nextKey := encodeKey(nextPosBuf)
				if prev, ok := bestG[nextKey]; ok && nextG >= prev {
					continue
				}

				h := mt.minCost(nextPosBuf)
				if h >= int(1e9) {
					continue
				}

				bestG[nextKey] = nextG
				nextPos := make([]point, n)
				copy(nextPos, nextPosBuf)
				heap.Push(pq, &node{
					pos: nextPos,
					g:   nextG,
					h:   h,
					f:   nextG + h,
				})
			}
		}

		for _, p := range cur.pos {
			occGrid[p.r][p.c] = false
		}
	}

	return -1
}

func minInstructionsForRegion(reg region) int {
	if len(reg.robots) == 0 {
		return 0
	}

	rows := len(reg.grid)
	cols := len(reg.grid[0])
	compID := make([][]int, rows)
	for r := 0; r < rows; r++ {
		compID[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			compID[r][c] = -1
		}
	}

	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	curComp := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if reg.grid[r][c] == '#' || compID[r][c] != -1 {
				continue
			}
			compID[r][c] = curComp
			q := []point{{r, c}}
			for head := 0; head < len(q); head++ {
				u := q[head]
				for _, d := range dirs {
					v := point{u.r + d.r, u.c + d.c}
					if v.r < 0 || v.r >= rows || v.c < 0 || v.c >= cols {
						continue
					}
					if reg.grid[v.r][v.c] != '#' && compID[v.r][v.c] == -1 {
						compID[v.r][v.c] = curComp
						q = append(q, v)
					}
				}
			}
			curComp++
		}
	}

	compRobots := make([][]point, curComp)
	compShelters := make([][]point, curComp)
	for _, p := range reg.robots {
		cid := compID[p.r][p.c]
		compRobots[cid] = append(compRobots[cid], p)
	}
	for _, p := range reg.shelters {
		cid := compID[p.r][p.c]
		compShelters[cid] = append(compShelters[cid], p)
	}

	total := 0
	for cid := 0; cid < curComp; cid++ {
		if len(compRobots[cid]) == 0 {
			continue
		}
		steps := solveSubproblemP1(reg.grid, compRobots[cid], compShelters[cid])
		if steps < 0 {
			return -1
		}
		total += steps
	}
	return total
}

func stepBroadcast(grid []string, pos []point, dr, dc int, occ [][]bool, order []int, nextBuf []point) {
	rows := len(grid)
	cols := len(grid[0])
	n := len(pos)

	for i := 0; i < n; i++ {
		nextBuf[i] = pos[i]
		occ[pos[i].r][pos[i].c] = true
		order[i] = i
	}

	for i := 1; i < n; i++ {
		keyIdx := order[i]
		j := i - 1
		for j >= 0 {
			a, b := pos[order[j]], pos[keyIdx]
			swap := false
			if dr > 0 && a.r < b.r {
				swap = true
			} else if dr < 0 && a.r > b.r {
				swap = true
			} else if dc > 0 && a.c < b.c {
				swap = true
			} else if dc < 0 && a.c > b.c {
				swap = true
			}
			if !swap {
				break
			}
			order[j+1] = order[j]
			j--
		}
		order[j+1] = keyIdx
	}

	for _, idx := range order {
		u := nextBuf[idx]
		vr, vc := u.r+dr, u.c+dc
		if vr < 0 || vr >= rows || vc < 0 || vc >= cols {
			continue
		}
		if grid[vr][vc] == '#' || occ[vr][vc] {
			continue
		}
		occ[u.r][u.c] = false
		occ[vr][vc] = true
		nextBuf[idx] = point{vr, vc}
	}

	for i := 0; i < n; i++ {
		occ[nextBuf[i].r][nextBuf[i].c] = false
	}
	sortPoints(nextBuf)
}

func minBroadcastInstructions(reg region) int {
	n := len(reg.robots)
	if n == 0 {
		return 0
	}

	rows := len(reg.grid)
	cols := len(reg.grid[0])

	isShelter := make([][]bool, rows)
	occ := make([][]bool, rows)
	for r := 0; r < rows; r++ {
		isShelter[r] = make([]bool, cols)
		occ[r] = make([]bool, cols)
	}
	for _, s := range reg.shelters {
		isShelter[s.r][s.c] = true
	}

	distToShelter := bfsDistToAnyShelter(reg.grid, reg.shelters)

	heuristic := func(pos []point) int {
		maxD := 0
		for _, p := range pos {
			d := distToShelter[p.r][p.c]
			if d >= int(1e9) {
				return int(1e9)
			}
			if d > maxD {
				maxD = d
			}
		}
		return maxD
	}

	isGoal := func(pos []point) bool {
		for i := 0; i < n; i++ {
			p := pos[i]
			if !isShelter[p.r][p.c] {
				return false
			}
			if i > 0 && pos[i-1] == p {
				return false
			}
		}
		return true
	}

	startPos := make([]point, n)
	copy(startPos, reg.robots)
	sortPoints(startPos)

	h0 := heuristic(startPos)
	if h0 >= int(1e9) {
		return -1
	}

	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &node{
		pos: startPos,
		g:   0,
		h:   h0,
		f:   h0,
	})

	visited := map[stateKey]int{encodeKey(startPos): 0}
	dirs := [4]point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	nextBuf := make([]point, n)
	orderBuf := make([]int, n)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*node)
		if isGoal(cur.pos) {
			return cur.g
		}
		curKey := encodeKey(cur.pos)
		if prev, ok := visited[curKey]; ok && cur.g > prev {
			continue
		}

		for _, d := range dirs {
			stepBroadcast(reg.grid, cur.pos, d.r, d.c, occ, orderBuf, nextBuf)
			nextG := cur.g + 1
			nextKey := encodeKey(nextBuf)
			if prev, ok := visited[nextKey]; ok && nextG >= prev {
				continue
			}
			h := heuristic(nextBuf)
			if h >= int(1e9) {
				continue
			}
			visited[nextKey] = nextG
			nextPos := make([]point, n)
			copy(nextPos, nextBuf)
			heap.Push(pq, &node{
				pos: nextPos,
				g:   nextG,
				h:   h,
				f:   nextG + h,
			})
		}
	}

	return -1
}

func Part1(raw string) any {
	lines := parse(raw)
	regions := parseRegions(lines)
	product := 1
	for _, reg := range regions {
		steps := minInstructionsForRegion(reg)
		product *= steps
	}
	return product
}

func Part2(raw string) any {
	lines := parse(raw)
	regions := parseRegions(lines)
	product := 1
	for _, reg := range regions {
		steps := minBroadcastInstructions(reg)
		product *= steps
	}
	return product
}

func main() {
	dir := fmt.Sprintf("day-%02d", 10)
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
