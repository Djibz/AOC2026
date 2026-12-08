package day08

import (
	"testing"
)

func TestPart1(t *testing.T) {
	if got := part1("../../inputs/examples/08.txt"); got != "dceacbed" {
		t.Errorf("part1 = %v, expected dceacbed", got)
	}
}

func TestPart2(t *testing.T) {
	if got := part2("../../inputs/examples/08.txt"); got != 0 {
		t.Errorf("part2 = %v, expected 0", got)
	}
}
