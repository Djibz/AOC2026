package day06

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/06.txt"); got != 10 {
		t.Errorf("part1 = %v, expected 0", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/06.txt"); got != 0 {
		t.Errorf("part2 = %v, expected 0", got)
	}
}
