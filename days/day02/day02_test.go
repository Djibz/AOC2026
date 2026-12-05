package day02

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/02.txt"); got != uint(16) {
		t.Errorf("part1 = %v, expected 16", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/02_2.txt"); got != uint(103) {
		t.Errorf("part2 = %v, expected 103", got)
	}
}
