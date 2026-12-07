package main

import (
	"fmt"
	"math/big"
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

// rule kinds: "at", "from", "between"
type rule struct {
	kind string
	name string
	a, b string
	x, y int // absolute coords for "at", offsets for "from"
}

func parseRules(raw string) []rule {
	var rules []rule
	pair := func(s string) (int, int, bool) {
		p := strings.Split(s, ",")
		if len(p) != 2 {
			return 0, 0, false
		}
		x, e1 := strconv.Atoi(p[0]) // Atoi accepts +/-
		y, e2 := strconv.Atoi(p[1])
		return x, y, e1 == nil && e2 == nil
	}
	for _, line := range parse(raw) {
		f := strings.Fields(line)
		if len(f) < 4 || f[1] != "is" {
			continue
		}
		switch {
		case f[2] == "at":
			if x, y, ok := pair(f[3]); ok {
				rules = append(rules, rule{kind: "at", name: f[0], x: x, y: y})
			}
		case f[2] == "between" && len(f) >= 6 && f[4] == "and":
			rules = append(rules, rule{kind: "between", name: f[0], a: f[3], b: f[5]})
		case len(f) >= 5 && f[3] == "from":
			if x, y, ok := pair(f[2]); ok {
				rules = append(rules, rule{kind: "from", name: f[0], a: f[4], x: x, y: y})
			}
		}
	}
	return rules
}

// ---- sparse exact linear system: sum(coef*var) = rhs ----

type row struct {
	c   map[int]*big.Rat
	rhs *big.Rat
}

func newRow() *row { return &row{c: map[int]*big.Rat{}, rhs: new(big.Rat)} }

func (r *row) add(v int, k int64) {
	cur, ok := r.c[v]
	if !ok {
		cur = new(big.Rat)
		r.c[v] = cur
	}
	cur.Add(cur, big.NewRat(k, 1))
	if cur.Sign() == 0 {
		delete(r.c, v)
	}
}

// r -= f * o
func (r *row) sub(f *big.Rat, o *row) {
	for v, k := range o.c {
		cur, ok := r.c[v]
		if !ok {
			cur = new(big.Rat)
			r.c[v] = cur
		}
		cur.Sub(cur, new(big.Rat).Mul(f, k))
		if cur.Sign() == 0 {
			delete(r.c, v)
		}
	}
	r.rhs.Sub(r.rhs, new(big.Rat).Mul(f, o.rhs))
}

type system struct {
	pivots map[int]*row // reduced row echelon form, keyed by pivot variable
	bad    bool         // inconsistent
}

func (s *system) insert(r *row) {
	// reduce by existing pivots (pivot rows never contain other pivot vars)
	keys := make([]int, 0, len(r.c))
	for v := range r.c {
		keys = append(keys, v)
	}
	for _, v := range keys {
		if p, ok := s.pivots[v]; ok {
			if k, still := r.c[v]; still {
				r.sub(new(big.Rat).Set(k), p)
			}
		}
	}
	if len(r.c) == 0 {
		if r.rhs.Sign() != 0 {
			s.bad = true
		}
		return
	}
	// choose smallest variable as pivot and normalize
	pv := -1
	for v := range r.c {
		if pv == -1 || v < pv {
			pv = v
		}
	}
	inv := new(big.Rat).Inv(r.c[pv])
	for _, k := range r.c {
		k.Mul(k, inv)
	}
	r.rhs.Mul(r.rhs, inv)
	// eliminate pv from other pivot rows
	for _, o := range s.pivots {
		if k, ok := o.c[pv]; ok {
			o.sub(new(big.Rat).Set(k), r)
		}
	}
	s.pivots[pv] = r
}

// solveAxis returns the value of target on one axis, and whether it is uniquely forced.
func solveAxis(rules []rule, axis int, target string) (*big.Rat, bool) {
	idx := map[string]int{}
	id := func(n string) int {
		if i, ok := idx[n]; ok {
			return i
		}
		idx[n] = len(idx)
		return idx[n]
	}
	s := &system{pivots: map[int]*row{}}
	for _, r := range rules {
		eq := newRow()
		switch r.kind {
		case "at": // v = c
			eq.add(id(r.name), 1)
			c := r.x
			if axis == 1 {
				c = r.y
			}
			eq.rhs.SetInt64(int64(c))
		case "from": // v - base = d
			eq.add(id(r.name), 1)
			eq.add(id(r.a), -1)
			d := r.x
			if axis == 1 {
				d = r.y
			}
			eq.rhs.SetInt64(int64(d))
		case "between": // 2z - a - b = 0
			eq.add(id(r.name), 2)
			eq.add(id(r.a), -1)
			eq.add(id(r.b), -1)
		}
		s.insert(eq)
	}
	if s.bad {
		return nil, false
	}
	t, ok := idx[target]
	if !ok {
		return nil, false
	}
	p, ok := s.pivots[t]
	if !ok || len(p.c) != 1 { // free, or tied to other free variables
		return nil, false
	}
	return p.rhs, true
}

func locate(raw, name string) any {
	rules := parseRules(raw)
	vx, ok1 := solveAxis(rules, 0, name)
	vy, ok2 := solveAxis(rules, 1, name)
	if !ok1 || !ok2 {
		return "unresolved"
	}
	if !vx.IsInt() || !vy.IsInt() {
		return fmt.Sprintf("non-integer (%s, %s)", vx.RatString(), vy.RatString())
	}
	return fmt.Sprintf("%s,%s", vx.RatString(), vy.RatString())
}

func Part1(raw string) any { return locate(raw, "SHOVEL") }
func Part2(raw string) any { return locate(raw, "X") }

func main() {
	dir := fmt.Sprintf("day-%02d", 7)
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

var _ = sort.Ints // keep import if you add deterministic ordering later
