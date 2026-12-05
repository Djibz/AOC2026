package day04

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/04.txt"); got != 31 {
		t.Errorf("part1 = %v, expected 31", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/04.txt"); got != 16 {
		t.Errorf("part2 = %v, expected 16", got)
	}
}
