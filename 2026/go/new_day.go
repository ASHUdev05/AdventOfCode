package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	year      = 2026
	userAgent = "github.com/your-username/aoc-2026 by your@email.com"
)

var errInputNotReady = errors.New("puzzle input not available yet")

func loadSession(baseDir string) (string, error) {
	envPath := filepath.Join(baseDir, ".env")
	if b, err := os.ReadFile(envPath); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if strings.TrimSpace(parts[0]) == "AOC_SESSION" {
				val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
				if val != "" {
					return val, nil
				}
			}
		}
	}
	if tok := strings.TrimSpace(os.Getenv("AOC_SESSION")); tok != "" {
		return tok, nil
	}
	return "", fmt.Errorf("missing AOC_SESSION in .env or environment")
}

func fetchInput(day int, session string) (string, error) {
	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Cookie", "session="+session)
	req.Header.Set("User-Agent", userAgent)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", fmt.Errorf("%w: day %d returned HTTP 404", errInputNotReady, day)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected HTTP %d fetching day %d input", resp.StatusCode, day)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func needsInputFetch(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
		return false, err
	}
	return info.Size() == 0, nil
}

func solutionTemplate(day int) string {
	return fmt.Sprintf(`package main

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
	return len(lines)
}

func Part2(raw string) any {
	lines := parse(raw)
	return len(lines)
}

func main() {
	dir := fmt.Sprintf("day-%%02d", %d)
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
`, day)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run new-day.go <day>")
		os.Exit(1)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > 12 {
		fmt.Println("Day must be between 1 and 12")
		os.Exit(1)
	}

	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	dayDir := filepath.Join(cwd, fmt.Sprintf("day-%02d", day))
	if err := os.MkdirAll(dayDir, 0o755); err != nil {
		panic(err)
	}

	inputPath := filepath.Join(dayDir, "input.txt")
	shouldFetch, err := needsInputFetch(inputPath)
	if err != nil {
		panic(err)
	}
	if shouldFetch {
		session, err := loadSession(cwd)
		if err != nil {
			panic(err)
		}
		input, err := fetchInput(day, session)
		if err != nil {
			if errors.Is(err, errInputNotReady) {
				fmt.Printf("Day %d input not released yet (HTTP 404); scaffolded directory without input.txt.\n", day)
			} else {
				fmt.Fprintf(os.Stderr, "Error fetching input: %v\n", err)
				os.Exit(1)
			}
		} else if err := os.WriteFile(inputPath, []byte(input), 0o644); err != nil {
			panic(err)
		}
	}

	samplePath := filepath.Join(dayDir, "sample.txt")
	if _, err := os.Stat(samplePath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(samplePath, []byte(""), 0o644); err != nil {
			panic(err)
		}
	}

	solPath := filepath.Join(dayDir, "solution.go")
	if _, err := os.Stat(solPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(solPath, []byte(solutionTemplate(day)), 0o644); err != nil {
			panic(err)
		}
	}

	fmt.Println("Ready:", dayDir)
}