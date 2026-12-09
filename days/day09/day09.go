package day09

import (
	"aoc2026/aoc"
	"aoc2026/lib"
)

func init() {
	aoc.Register(9, aoc.Solution{Part1: part1, Part2: part2})
}

func part1(input string) any {
	matrix, height, length := lib.CoordinatesFiltered(input, '.')

	for {
		placed := false
		for x := range height {
			for y := range length {
				c := lib.Coordinate{X: x, Y: y}
				if _, ok := matrix[c]; !ok {
					if placeIfCan(c, matrix, height, length) {
						placed = true
					}
				}
			}
		}

		if !placed {
			break
		}
	}

	lib.DisplayCoordinates(matrix)

	total := 0
	for coordinate, r := range matrix {
		var base int
		switch r {
		case '|':
			base = 2
		case '-':
			base = 3
		case 'F':
			base = 5
		case '7':
			base = 7
		case 'L':
			base = 11
		case 'J':
			base = 13
		default:
			base = 0
		}

		total += base * (1 + coordinate.X + coordinate.Y*1000)
	}

	return total
}

func placeIfCan(coordinate lib.Coordinate, matrix map[lib.Coordinate]rune, height int, length int) bool {
	n := connectWith(North, coordinate, matrix, height, length)
	s := connectWith(South, coordinate, matrix, height, length)
	e := connectWith(East, coordinate, matrix, height, length)
	w := connectWith(West, coordinate, matrix, height, length)

	if n == Yes && s == Yes {
		matrix[coordinate] = '|'
	} else if e == Yes && w == Yes {
		matrix[coordinate] = '-'
	} else if n == Yes && e == Yes {
		matrix[coordinate] = 'L'
	} else if n == Yes && w == Yes {
		matrix[coordinate] = 'J'
	} else if s == Yes && e == Yes {
		matrix[coordinate] = 'F'
	} else if s == Yes && w == Yes {
		matrix[coordinate] = '7'
	} else if n == No && s == No {
		matrix[coordinate] = '-'
	} else if e == No && w == No {
		matrix[coordinate] = '|'
	} else if n == No && e == No {
		matrix[coordinate] = '7'
	} else if n == No && w == No {
		matrix[coordinate] = 'F'
	} else if s == No && e == No {
		matrix[coordinate] = 'J'
	} else if s == No && w == No {
		matrix[coordinate] = 'L'
	} else {
		return false
	}

	return true
}

type Direction int

const (
	North Direction = iota
	South
	East
	West
)

type Result int

const (
	Yes Result = iota
	Maybe
	No
)

func boolToResult(b bool) Result {
	if b {
		return Yes
	} else {
		return No
	}
}

func connectWith(direction Direction, coordinate lib.Coordinate, matrix map[lib.Coordinate]rune, height int, length int) Result {
	var c lib.Coordinate

	switch direction {
	case North:
		c = lib.Coordinate{X: coordinate.X - 1, Y: coordinate.Y}
	case South:
		c = lib.Coordinate{X: coordinate.X + 1, Y: coordinate.Y}
	case East:
		c = lib.Coordinate{X: coordinate.X, Y: coordinate.Y + 1}
	case West:
		c = lib.Coordinate{X: coordinate.X, Y: coordinate.Y - 1}
	}

	if c.X < 0 || c.X >= height {
		return No
	}

	if c.Y < 0 || c.Y >= length {
		return No
	}

	r, ok := matrix[c]
	if !ok {
		return Maybe
	}

	switch direction {
	case South:
		return boolToResult(r == 'L' || r == 'J' || r == '|')
	case North:
		return boolToResult(r == 'F' || r == '7' || r == '|')
	case West:
		return boolToResult(r == 'F' || r == 'L' || r == '-')
	case East:
		return boolToResult(r == 'J' || r == '7' || r == '-')
	}

	return No
}

func printTime(matrix map[lib.Coordinate]rune) int {
	total := 0
	for coordinate, r := range matrix {
		var base int
		switch r {
		case '|':
			base = 2
		case '-':
			base = 3
		case 'F':
			base = 5
		case '7':
			base = 7
		case 'L':
			base = 11
		case 'J':
			base = 13
		default:
			base = 0
		}

		total += base * (1 + coordinate.X + coordinate.Y*1000)
	}

	return total
}

func part2(input string) any {
	return 0
}
