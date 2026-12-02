package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var rank = [256]uint8{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func main() {
	input, err := readInput()
	if err != nil {
		panic(err)
	}

	program := strings.TrimSpace(string(input))

	fmt.Println("part 1:", part1(program))
	fmt.Println("part 2:", part2(program))
}

func readInput() ([]byte, error) {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile("input.txt")
}

func part1(program string) int {
	if len(program) == 0 {
		return 0
	}

	wraps := 0
	if program[0] == 'r' {
		wraps++
	}
	for i := 1; i < len(program); i++ {
		if rank[program[i]] <= rank[program[i-1]] {
			wraps++
		}
	}

	return int(rank[program[len(program)-1]]) + 6*wraps
}

func part2(program string) int {
	discount := 0
	for i := range len(program) {
		discount = max(discount, (6-int(rank[program[i]]))%6)
	}
	return 6*len(program) - discount
}
