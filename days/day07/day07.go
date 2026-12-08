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

	locations := map[string]lib.Coordinate{}

	operations := map[string][]any{}

	rfroms := map[from][]string{}
	rbetweens := map[between][]string{}

	for line := range lib.Lines(input) {
		if m := rPos.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			locations[m[1]] = lib.Coordinate{X: x, Y: y}
		} else if m := rFrom.FindStringSubmatch(line); len(m) > 0 {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])

			op := from{from: m[4], X: x, Y: y}
			operations[m[1]] = append(operations[m[1]], op)
			rfroms[op] = append(rfroms[op], m[1])
		} else if m := rBet.FindStringSubmatch(line); len(m) > 0 {
			op := between{a: m[2], b: m[3]}
			operations[m[1]] = append(operations[m[1]], op)
			rbetweens[op] = append(rbetweens[op], m[1])
		} else {
			panic(line)
		}
	}

	fmt.Println(rfroms)

	// X := findCoordinates("RQV", "X", locations, backwards)

	return 0

	// return fmt.Sprintf("%d,%d", X.X, X.Y)
}

func findCoordinates(location string, previous string, list map[string]any, backs map[string][]from) lib.Coordinate {

	fmt.Println("Node :", location)
	fmt.Println("list :", list[location])
	fmt.Println("back :", backs[location])
	fmt.Println()

	if c, ok := list[location].(lib.Coordinate); ok {
		return c
	}
	if from, ok := list[location].(from); ok && from.from != previous {
		return from.build(findCoordinates(from.from, location, list, backs))
	}
	if froms, ok := backs[location]; ok {
		for _, f := range froms {
			if f.from != previous {
				return f.build(findCoordinates(f.from, location, list, backs))
			}
		}
	}
	if between, ok := list[location].(between); ok {
		return between.build(findCoordinates(between.a, location, list, backs), findCoordinates(between.b, previous, list, backs))
	}
	panic("oh  oh")
}
