package day09

import (
	"aoc2026/lib"
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/09.txt"); got != 290521 {
		t.Errorf("part1 = %v, expected 0", got)
	}
}

func TestCount(t *testing.T) {
	// F-7
	// |#|
	// L-J
	matrix := map[lib.Coordinate]rune{
		{X: 0, Y: 0}: 'F', {X: 0, Y: 1}: '-', {X: 0, Y: 2}: '7',
		{X: 1, Y: 0}: '|', {X: 1, Y: 1}: '#', {X: 1, Y: 2}: '|',
		{X: 2, Y: 0}: 'L', {X: 2, Y: 1}: '-', {X: 2, Y: 2}: 'J',
	}

	if got := printTime(matrix); got != 50104 {
		t.Errorf("printTime = %v, expected 50104", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/09.txt"); got != 0 {
		t.Errorf("part2 = %v, expected 0", got)
	}
}
