package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type opKind int

const (
	opAdd opKind = iota // acc = acc + X
	opSub               // acc = X - acc
)

type condKind int

const (
	condNone    condKind = iota
	condLess             // if acc < Y
	condGreater          // if acc > Y
)

type instruction struct {
	op        opKind
	operand   int64
	cond      condKind
	threshold int64
}

type interval struct {
	lo, hi int64 // inclusive
}

const (
	negInf int64 = math.MinInt64 / 4
	posInf int64 = math.MaxInt64 / 4
)

func parse(raw string) []string {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	if normalized == "" {
		return nil
	}
	return strings.Split(normalized, "\n")
}

func parseProgram(lines []string) []instruction {
	var prog []instruction
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var inst instruction
		stmtPart := line
		if idx := strings.Index(line, " if "); idx != -1 {
			stmtPart = strings.TrimSpace(line[:idx])
			condPart := strings.TrimSpace(line[idx+4:])

			switch {
			case strings.HasPrefix(condPart, "acc < "):
				val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(condPart, "acc < ")), 10, 64)
				if err != nil {
					panic(err)
				}
				inst.cond = condLess
				inst.threshold = val
			case strings.HasPrefix(condPart, "acc > "):
				val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(condPart, "acc > ")), 10, 64)
				if err != nil {
					panic(err)
				}
				inst.cond = condGreater
				inst.threshold = val
			default:
				panic("unsupported condition: " + line)
			}
		}

		switch {
		case strings.HasPrefix(stmtPart, "acc = acc + "):
			val, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(stmtPart, "acc = acc + ")), 10, 64)
			if err != nil {
				panic(err)
			}
			inst.op = opAdd
			inst.operand = val
		case strings.HasPrefix(stmtPart, "acc = ") && strings.HasSuffix(stmtPart, " - acc"):
			middle := strings.TrimSuffix(strings.TrimPrefix(stmtPart, "acc = "), " - acc")
			val, err := strconv.ParseInt(strings.TrimSpace(middle), 10, 64)
			if err != nil {
				panic(err)
			}
			inst.op = opSub
			inst.operand = val
		default:
			panic("unsupported instruction: " + line)
		}

		prog = append(prog, inst)
	}
	return prog
}

func runProgram(prog []instruction, startAcc int64) int64 {
	acc := startAcc
	for _, inst := range prog {
		shouldRun := false
		switch inst.cond {
		case condNone:
			shouldRun = true
		case condLess:
			shouldRun = acc < inst.threshold
		case condGreater:
			shouldRun = acc > inst.threshold
		}
		if !shouldRun {
			continue
		}
		switch inst.op {
		case opAdd:
			acc = acc + inst.operand
		case opSub:
			acc = inst.operand - acc
		}
	}
	return acc
}

func intersect(a, b interval) (interval, bool) {
	lo := a.lo
	if b.lo > lo {
		lo = b.lo
	}
	hi := a.hi
	if b.hi < hi {
		hi = b.hi
	}
	if lo > hi {
		return interval{}, false
	}
	return interval{lo: lo, hi: hi}, true
}

// invertOp maps an output interval [out.lo, out.hi] back to its pre-operation interval.
func invertOp(inst instruction, out interval) interval {
	switch inst.op {
	case opAdd:
		// next = prev + operand  =>  prev = next - operand
		return interval{lo: out.lo - inst.operand, hi: out.hi - inst.operand}
	case opSub:
		// next = operand - prev  =>  prev = operand - next (reverses bounds)
		return interval{lo: inst.operand - out.hi, hi: inst.operand - out.lo}
	default:
		panic("unknown op")
	}
}

func mergeIntervals(ivs []interval) []interval {
	if len(ivs) == 0 {
		return nil
	}
	sort.Slice(ivs, func(i, j int) bool {
		if ivs[i].lo != ivs[j].lo {
			return ivs[i].lo < ivs[j].lo
		}
		return ivs[i].hi < ivs[j].hi
	})
	merged := []interval{ivs[0]}
	for _, cur := range ivs[1:] {
		last := &merged[len(merged)-1]
		if cur.lo <= last.hi+1 {
			if cur.hi > last.hi {
				last.hi = cur.hi
			}
		} else {
			merged = append(merged, cur)
		}
	}
	return merged
}

func stepBackward(inst instruction, outputs []interval) []interval {
	var next []interval

	var trueDomain, falseDomain interval
	hasFalse := false

	switch inst.cond {
	case condNone:
		trueDomain = interval{lo: negInf, hi: posInf}
	case condLess:
		trueDomain = interval{lo: negInf, hi: inst.threshold - 1}
		falseDomain = interval{lo: inst.threshold, hi: posInf}
		hasFalse = true
	case condGreater:
		trueDomain = interval{lo: inst.threshold + 1, hi: posInf}
		falseDomain = interval{lo: negInf, hi: inst.threshold}
		hasFalse = true
	}

	for _, out := range outputs {
		// Case 1: instruction executed
		pre := invertOp(inst, out)
		if valid, ok := intersect(pre, trueDomain); ok {
			next = append(next, valid)
		}

		// Case 2: instruction skipped (acc unchanged)
		if hasFalse {
			if valid, ok := intersect(out, falseDomain); ok {
				next = append(next, valid)
			}
		}
	}

	return mergeIntervals(next)
}

func Part1(raw string) any {
	prog := parseProgram(parse(raw))
	return runProgram(prog, 2026)
}

func Part2(raw string) any {
	prog := parseProgram(parse(raw))
	intervals := []interval{{lo: 2026, hi: 2026}}

	for i := len(prog) - 1; i >= 0; i-- {
		intervals = stepBackward(prog[i], intervals)
	}

	var total int64
	for _, iv := range intervals {
		total += iv.hi - iv.lo + 1
	}
	return total
}

func main() {
	dir := fmt.Sprintf("day-%02d", 11)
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
