package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := readInput()
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(input)), "\n")

	fmt.Println("part 1:", part1(lines))
	fmt.Println("part 2:", part2(lines))
}

func readInput() ([]byte, error) {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile("input.txt")
}

func part1(lines []string) int {
	return commonProduct(lines, false)
}

func part2(lines []string) int {
	return commonProduct(lines, true)
}

func commonProduct(lines []string, least bool) int {
	counts := make(map[int]int)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	ids := make([]int, 0, len(counts))
	for id := range counts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int {
		if counts[a] != counts[b] {
			if least {
				return counts[a] - counts[b]
			}
			return counts[b] - counts[a]
		}
		return a - b
	})
	if len(ids) < 3 {
		panic("need at least three distinct IDs")
	}
	return ids[0] * ids[1] * ids[2]
}
