package day08

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"fmt"
	"iter"
	"strconv"
)

func init() {
	aoc.Register(8, aoc.Solution{Part1: part1, Part2: part2})
}

func reverse(s string) string {
	reversed := ""

	for _, l := range s {
		reversed = string(l) + reversed
	}

	return reversed
}

func part1(input string) any {
	var seed string
	var start int
	var length int

	next, stop := iter.Pull2(lib.Lines(input))
	defer stop()

	l, _, _ := next()
	fmt.Sscanf(l, "Seed: %s", &seed)
	l, _, _ = next()
	fmt.Sscanf(l, "Password start: %d", &start)
	l, _, _ = next()
	fmt.Sscanf(l, "Password length: %d", &length)

	chain := seed

	for i := 0; len(chain) < start-1+length; i++ {
		chain += reverse(chain[i : i+i+1])
	}

	return chain[start-1 : start-1+length]
}

func part2(input string) any {
	var seed string
	var start int
	var length int

	next, stop := iter.Pull2(lib.Lines(input))
	defer stop()

	l, _, _ := next()
	fmt.Sscanf(l, "Seed: %s", &seed)
	l, _, _ = next()
	fmt.Sscanf(l, "Password start: %d", &start)
	start, _ = strconv.Atoi(fmt.Sprintf("100000000000000%d", start))
	l, _, _ = next()
	fmt.Sscanf(l, "Password length: %d", &length)

	return 1
}

func getWord(start int, length int) string {
	return ""
}
