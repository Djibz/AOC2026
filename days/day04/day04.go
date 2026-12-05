package day04

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"strings"
)

func init() {
	aoc.Register(4, aoc.Solution{Part1: part1, Part2: part2})
}

func getLetter(chain string, offset int, step int) (rune, bool) {
	current := '?'
	for i := offset; i < len(chain); i += step {
		l := rune(chain[i])
		if l != '?' {
			if current == '?' {
				current = l
			} else if current != l {
				return '?', false
			}
		}
	}

	return current, true
}

func checkOfSize(chain string, step int) bool {
	for j := range step {
		_, ok := getLetter(chain, j, step)
		if !ok {
			return false
		}
	}

	return true
}

func part1(input string) any {
	total := 0

	for line := range lib.Lines(input) {
		for i := 1; i < len(line)+1; i++ {
			if checkOfSize(line, i) {
				total += i
				break
			}
		}
	}

	return total
}

func part2(input string) any {
	var barcode strings.Builder
	for line := range lib.Lines(input) {
		barcode.WriteString(line)
	}

	for i := 1; i < len(barcode.String())+1; i++ {
		if checkOfSize(barcode.String(), i) {
			return i
		}
	}

	return nil
}
