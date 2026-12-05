package day03

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/03.txt"); got != uint(5) {
		t.Errorf("part1 = %v, expected 2", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/03.txt"); got != uint(103) {
		t.Errorf("part2 = %v, expected 196", got)
	}
}
