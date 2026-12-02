package day01

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"strconv"
)

func init() {
	aoc.Register(1, aoc.Solution{Part1: part1, Part2: part2})
}

func part1(input string) any {
	counts := make(map[int]int)

	for line := range lib.Lines(input) {
		n, _ := strconv.Atoi(line)
		counts[n] = counts[n] + 1
	}

	total := 1

	for range 3 {
		best_c := 0
		best_n := 0
		for n, c := range counts {
			if c > best_c {
				best_c = c
				best_n = n
			}
		}

		delete(counts, best_n)

		total *= best_n
	}

	return total
}

func part2(input string) any {
	counts := make(map[int]int)

	for line := range lib.Lines(input) {
		n, _ := strconv.Atoi(line)
		counts[n] = counts[n] + 1
	}

	total := 1

	for range 3 {
		best_c := -1
		best_n := 0
		for n, c := range counts {
			if c < best_c || best_c == -1 {
				best_c = c
				best_n = n
			}
		}

		delete(counts, best_n)

		total *= best_n
	}

	return total
}
