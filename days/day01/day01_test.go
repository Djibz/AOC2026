package day01

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/01.txt"); got != 186276 {
		t.Errorf("part1 = %v, expected 186276", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/01.txt"); got != 193050 {
		t.Errorf("part1 = %v, expected 193050", got)
	}
}
