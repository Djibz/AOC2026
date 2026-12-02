package aoc

import (
	"maps"
	"slices"
)

type Solution struct {
	Part1, Part2 func(input_path string) any
}

var registry = map[int]Solution{}

func Register(day int, s Solution)  { registry[day] = s }
func Get(day int) (Solution, bool)  { s, ok := registry[day]; return s, ok }
func Days() []int                   { return slices.Sorted(maps.Keys(registry)) }