package main

import (
	"container/heap"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const inf = int64(1) << 60

// Sides: 0=left, 1=top, 2=right, 3=bottom.
type room struct {
	rec []string // recursive-mode template
	mun []string // mundane-mode walls/floors
}

type summary struct {
	dist [4][4]int64 // door-to-door distances between the block's four ports
	has  [4]bool     // does the port exist (open cell / door)?
}

func parse(raw string) map[byte]room {
	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	hdr := regexp.MustCompile(`^Room "(.)":\s*$`)
	rooms := map[byte]room{}
	block := func(i *int) []string {
		for *i < len(lines) && strings.TrimSpace(lines[*i]) == "" {
			*i++
		}
		var out []string
		for *i < len(lines) && strings.TrimSpace(lines[*i]) != "" {
			out = append(out, strings.TrimSpace(lines[*i]))
			*i++
		}
		return out
	}
	for i := 0; i < len(lines); {
		m := hdr.FindStringSubmatch(lines[i])
		if m == nil {
			i++
			continue
		}
		i++
		rec := block(&i)
		mun := block(&i)
		rooms[m[1][0]] = room{rec, mun}
	}
	return rooms
}

var dirs = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// level0 computes door positions and door-to-door distances inside one mundane room.
func level0(rm room) summary {
	mun := rm.mun
	n := len(mun)
	var ports [4][2]int
	var s summary
	for i := 0; i < n; i++ {
		if mun[i][0] == '.' {
			ports[0], s.has[0] = [2]int{i, 0}, true
		}
		if mun[0][i] == '.' {
			ports[1], s.has[1] = [2]int{0, i}, true
		}
		if mun[i][n-1] == '.' {
			ports[2], s.has[2] = [2]int{i, n - 1}, true
		}
		if mun[n-1][i] == '.' {
			ports[3], s.has[3] = [2]int{n - 1, i}, true
		}
	}
	for a := 0; a < 4; a++ {
		for b := 0; b < 4; b++ {
			s.dist[a][b] = inf
		}
		if !s.has[a] {
			continue
		}
		d := make([][]int64, n)
		for i := range d {
			d[i] = make([]int64, n)
			for j := range d[i] {
				d[i][j] = -1
			}
		}
		q := [][2]int{ports[a]}
		d[ports[a][0]][ports[a][1]] = 0
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			for _, dd := range dirs {
				r, c := p[0]+dd[0], p[1]+dd[1]
				if r >= 0 && c >= 0 && r < n && c < n && mun[r][c] == '.' && d[r][c] < 0 {
					d[r][c] = d[p[0]][p[1]] + 1
					q = append(q, [2]int{r, c})
				}
			}
		}
		for b := 0; b < 4; b++ {
			if s.has[b] && d[ports[b][0]][ports[b][1]] >= 0 {
				s.dist[a][b] = d[ports[b][0]][ports[b][1]]
			}
		}
	}
	return s
}

type item struct {
	d    int64
	node int
}
type pq []item

func (p pq) Len() int           { return len(p) }
func (p pq) Less(i, j int) bool { return p[i].d < p[j].d }
func (p pq) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)        { *p = append(*p, x.(item)) }
func (p *pq) Pop() any          { o := *p; x := o[len(o)-1]; *p = o[:len(o)-1]; return x }

// lift builds the next level: each room's template is an m x m grid of
// previous-level blocks. A block is summarised by its four central ports.
func lift(rooms map[byte]room, prev map[byte]summary) map[byte]summary {
	out := map[byte]summary{}
	for name, rm := range rooms {
		m := len(rm.rec)
		mid := m / 2
		id := func(r, c, s int) int { return (r*m+c)*4 + s }
		portNode := [4]int{id(mid, 0, 0), id(0, mid, 1), id(mid, m-1, 2), id(m-1, mid, 3)}
		type edge struct {
			to int
			w  int64
		}
		adj := make([][]edge, m*m*4)
		for r := 0; r < m; r++ {
			for c := 0; c < m; c++ {
				p := prev[rm.rec[r][c]]
				for a := 0; a < 4; a++ {
					for b := 0; b < 4; b++ {
						if a != b && p.dist[a][b] < inf {
							adj[id(r, c, a)] = append(adj[id(r, c, a)], edge{id(r, c, b), p.dist[a][b]})
						}
					}
				}
				if c+1 < m && p.has[2] && prev[rm.rec[r][c+1]].has[0] {
					adj[id(r, c, 2)] = append(adj[id(r, c, 2)], edge{id(r, c+1, 0), 1})
					adj[id(r, c+1, 0)] = append(adj[id(r, c+1, 0)], edge{id(r, c, 2), 1})
				}
				if r+1 < m && p.has[3] && prev[rm.rec[r+1][c]].has[1] {
					adj[id(r, c, 3)] = append(adj[id(r, c, 3)], edge{id(r+1, c, 1), 1})
					adj[id(r+1, c, 1)] = append(adj[id(r+1, c, 1)], edge{id(r, c, 3), 1})
				}
			}
		}
		var s summary
		for a := 0; a < 4; a++ {
			pn := portNode
			s.has[a] = prev[rm.rec[pn[a]/4/m][pn[a]/4%m]].has[pn[a]%4]
			for b := 0; b < 4; b++ {
				s.dist[a][b] = inf
			}
			if !s.has[a] {
				continue
			}
			d := make([]int64, len(adj))
			for i := range d {
				d[i] = inf
			}
			d[pn[a]] = 0
			h := &pq{{0, pn[a]}}
			for h.Len() > 0 {
				it := heap.Pop(h).(item)
				if it.d > d[it.node] {
					continue
				}
				for _, e := range adj[it.node] {
					if nd := it.d + e.w; nd < d[e.to] {
						d[e.to] = nd
						heap.Push(h, item{nd, e.to})
					}
				}
			}
			for b := 0; b < 4; b++ {
				s.dist[a][b] = d[pn[b]]
			}
		}
		out[name] = s
	}
	return out
}

// solve: start from a recursive deployment of T, do `expansions` recursive
// expansions, deploy everything in mundane mode, return left->right distance.
func solve(rooms map[byte]room, expansions int) int64 {
	cur := map[byte]summary{}
	for k, rm := range rooms {
		cur[k] = level0(rm)
	}
	for i := 0; i <= expansions; i++ { // T's own diagram is one level already
		cur = lift(rooms, cur)
	}
	if d := cur['T'].dist[0][2]; d < inf {
		return d
	}
	return -1
}

// bruteForce builds the real grid (only feasible for small expansion counts).
func bruteForce(rooms map[byte]room, expansions int) int64 {
	cur := make([][]byte, len(rooms['T'].rec))
	for i, l := range rooms['T'].rec {
		cur[i] = []byte(l)
	}
	for e := 0; e < expansions; e++ {
		M, m := len(cur), len(rooms['T'].rec)
		nw := make([][]byte, M*m)
		for i := range nw {
			nw[i] = make([]byte, M*m)
		}
		for r := 0; r < M; r++ {
			for c := 0; c < M; c++ {
				rec := rooms[cur[r][c]].rec
				for a := 0; a < m; a++ {
					for b := 0; b < m; b++ {
						nw[r*m+a][c*m+b] = rec[a][b]
					}
				}
			}
		}
		cur = nw
	}
	M, n := len(cur), len(rooms['T'].mun)
	H := M * n
	grid := make([]byte, H*H)
	for r := 0; r < M; r++ {
		for c := 0; c < M; c++ {
			mu := rooms[cur[r][c]].mun
			for a := 0; a < n; a++ {
				for b := 0; b < n; b++ {
					grid[(r*n+a)*H+c*n+b] = mu[a][b]
				}
			}
		}
	}
	dist := make([]int32, H*H)
	for i := range dist {
		dist[i] = -1
	}
	q := make([]int32, 0, H*H/4)
	for r := 0; r < H; r++ {
		if grid[r*H] == '.' {
			dist[r*H] = 0
			q = append(q, int32(r*H))
		}
	}
	for head := 0; head < len(q); head++ {
		p := int(q[head])
		r, c := p/H, p%H
		if c == H-1 {
			return int64(dist[p])
		}
		for _, d := range dirs {
			a, b := r+d[0], c+d[1]
			if a >= 0 && b >= 0 && a < H && b < H && grid[a*H+b] == '.' && dist[a*H+b] < 0 {
				dist[a*H+b] = dist[p] + 1
				q = append(q, int32(a*H+b))
			}
		}
	}
	return -1
}

// sanityCheck compares the fast method with brute force on small expansion
// counts, since the fast method only crosses block borders through each
// side's central door.
func sanityCheck(rooms map[byte]room) {
	m, n := len(rooms['T'].rec), len(rooms['T'].mun)
	for e := 0; e <= 2; e++ {
		side := n
		for i := 0; i <= e; i++ {
			side *= m
		}
		if side > 3200 {
			break
		}
		if f, b := solve(rooms, e), bruteForce(rooms, e); f != b {
			fmt.Fprintf(os.Stderr, "WARNING: expansions=%d fast=%d brute=%d (central-door assumption broken)\n", e, f, b)
		}
	}
}

func Part1(raw string) any {
	rooms := parse(raw)
	sanityCheck(rooms)
	return solve(rooms, 8)
}

func Part2(raw string) any {
	return "not unlocked yet"
}

func main() {
	dir := fmt.Sprintf("day-%02d", 12)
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
