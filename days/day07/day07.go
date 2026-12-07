package day07

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"fmt"
	"regexp"
	"strconv"
)

func init() {
	aoc.Register(7, aoc.Solution{Part1: part1, Part2: part2})
}

type from struct {
	from string
	X    int
	Y    int
}

type between struct {
	a string
	b string
}

type opposite struct {
	of string
	by string
}

type couple struct {
	a string
	b string
}

func (f from) build(base lib.Coordinate) lib.Coordinate {
	return lib.Coordinate{X: base.X + f.X, Y: base.Y + f.Y}
}

func (between) build(a lib.Coordinate, b lib.Coordinate) lib.Coordinate {
	return lib.Coordinate{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
}

func (opposite) build(of lib.Coordinate, by lib.Coordinate) lib.Coordinate {
	return lib.Coordinate{X: (by.X * 2) - of.X, Y: (by.Y * 2) - of.Y}
}

func part1(input string) any {
	rPos, _ := regexp.Compile(`^(\w+) is at (\d+),(\d+)$`)
	rFrom, _ := regexp.Compile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	rBet, _ := regexp.Compile(`^(\w+) is between (\w+) and (\w+)$`)

	coordinates := map[string]lib.Coordinate{}
	froms := map[string]from{}
	betweens := map[string]between{}

	for line := range lib.Lines(input) {
		if m := rPos.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			coordinates[m[1]] = lib.Coordinate{X: x, Y: y}
		} else if m := rFrom.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			froms[m[1]] = from{from: m[4], X: x, Y: y}
		} else if m := rBet.FindStringSubmatch(line); len(m) > 0 {
			betweens[m[1]] = between{a: m[2], b: m[3]}
		} else {
			panic(line)
		}
	}

	for {
		if shovel, ok := coordinates["SHOVEL"]; ok {
			return shovel
		}

		for loc, f := range froms {
			if c, ok := coordinates[f.from]; ok {
				coordinates[loc] = f.build(c)
				delete(froms, loc)
			}
		}

		for loc, bet := range betweens {
			a, aok := coordinates[bet.a]
			b, bok := coordinates[bet.b]
			if aok && bok {
				coordinates[loc] = bet.build(a, b)
				delete(froms, loc)
			}
		}
	}
}

func part2(input string) any {
	rPos, _ := regexp.Compile(`^(\w+) is at (\d+),(\d+)$`)
	rFrom, _ := regexp.Compile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	rBet, _ := regexp.Compile(`^(\w+) is between (\w+) and (\w+)$`)

	locations := map[string]any{}
	backwards := map[string]from{}
	bitwin := map[couple][]string{}
	// opposites := map[string]opposite{}

	for line := range lib.Lines(input) {
		if m := rPos.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			locations[m[1]] = lib.Coordinate{X: x, Y: y}
		} else if m := rFrom.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			locations[m[1]] = from{from: m[4], X: x, Y: y}
			backwards[m[4]] = from{from: m[1], X: -x, Y: -y}
		} else if m := rBet.FindStringSubmatch(line); len(m) > 0 {
			locations[m[1]] = between{a: m[2], b: m[3]}

			if _, ok := bitwin[couple{a: m[2], b: m[3]}]; ok {
				bitwin[couple{a: m[2], b: m[3]}] = append(bitwin[couple{a: m[2], b: m[3]}], m[1])
			} else if _, ok := bitwin[couple{a: m[3], b: m[2]}]; ok {
				bitwin[couple{a: m[3], b: m[2]}] = append(bitwin[couple{a: m[3], b: m[2]}], m[1])
			} else {
				bitwin[couple{a: m[2], b: m[3]}] = []string{}
			}

			// opposites[m[2]] = opposite{of: m[3], by: m[1]}
			// opposites[m[3]] = opposite{of: m[2], by: m[1]}
		} else {
			panic(line)
		}
	}

	X := findCoordinates("RQV", locations, backwards)

	return fmt.Sprintf("%d,%d", X.X, X.Y)
}

func findCoordinates(location string, list map[string]any, backs map[string]from) lib.Coordinate {
	fmt.Println(location)
	fmt.Println(list[location])
	fmt.Println("back", backs[location])

	if c, ok := list[location].(lib.Coordinate); ok {
		return c
	}
	if from, ok := list[location].(from); ok {
		return from.build(findCoordinates(from.from, list, backs))
	}
	if from, ok := backs[location]; ok {
		return from.build(findCoordinates(from.from, list, backs))
	}
	if between, ok := list[location].(between); ok {
		return between.build(findCoordinates(between.a, list, backs), findCoordinates(between.b, list, backs))
	}
	panic("oh  oh")

	// if opposite, ok := bitwin[location]; ok {
	// 	return opposite.build(findCoordinates(opposite.of, list, bitwin), findCoordinates(opposite.by, list, opposites))
	// } else {
	// 	panic("oh  oh")
	// }

}
