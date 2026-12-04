package day02

import (
	"aoc2026/aoc"
	"aoc2026/lib"
)

func init() {
	aoc.Register(2, aoc.Solution{Part1: part1, Part2: part2})
}

var colors = map[rune]uint{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func getDistance(a rune, b rune) uint {
	i_a := colors[a]
	i_b := colors[b]

	if i_a < i_b {
		return i_b - i_a
	}

	return 6 - i_a + i_b
}

func part1(input string) any {
	current := 'r'
	var distance uint = 0

	for letter := range lib.Letters(input) {
		distance += getDistance(current, letter)
		current = letter
	}

	return distance
}

func part2(input string) any {
	counts := map[uint]uint{
		0: 0,
		1: 0,
		2: 0,
		3: 0,
		4: 0,
		5: 0,
	}

	for letter := range lib.Letters(input) {
		counts[colors[letter]]++
	}

	size := uint(0)
	for _, c := range counts {
		size += c
	}

	current := uint(0)
	total := uint(0)

MainLoop:
	for {
		for i := range uint(6) {
			best_target := (6 + current - i) % 6
			if counts[best_target] > 0 {
				counts[best_target]--
				total += 6 - i
				current = best_target
				continue MainLoop
			}
		}
		return total
	}
}
