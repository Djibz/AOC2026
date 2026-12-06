package day03

import (
	"aoc2026/aoc"
	"aoc2026/lib"
)

func init() {
	aoc.Register(3, aoc.Solution{Part1: part1, Part2: part2})
}

func part1_(input string) any {
	matrix := lib.BooleanMatrix(input, '#')

	hsize := len(matrix)
	vsize := len(matrix[0])

	count := uint(0)

	for x, l := range matrix {
		for y, tree := range l {
			if tree {
				size := 1
				for {
					if x+size >= hsize || y+size >= vsize {
						break
					}

					if matrix[x+size][y] && matrix[x][y+size] && matrix[x+size][y+size] {
						count++
					}

					size++
				}
			}
		}
	}

	return count
}

func part1(input string) any {
	coordinates := lib.Coordinates(input, '#')

	count := 0

	for c1 := range coordinates {
		coordinates[c1] = true
		for c2, r := range coordinates {
			if !r {
				if c1.X == c2.X || c1.Y == c2.Y {
					continue
				}

				x_dist := c2.X - c1.X
				y_dist := c2.Y - c1.Y

				if x_dist != y_dist {
					continue
				}

				c3 := lib.Coordinate{c1.X + x_dist, c1.Y}
				c4 := lib.Coordinate{c1.X, c1.Y + y_dist}
				_, ok3 := coordinates[c3]
				_, ok4 := coordinates[c4]
				if ok3 && ok4 {
					count++
				}
			}
		}
	}

	return count
}

func part2(input string) any {
	coordinates := lib.Coordinates(input, '#')

	count := 0

	for c1 := range coordinates {
		//coordinates[c1] = true
		for c2, r := range coordinates {
			if !r && c1 != c2 {
				x_dist := c2.X - c1.X
				y_dist := c2.Y - c1.Y

				var c3 lib.Coordinate
				var c4 lib.Coordinate

				if x_dist == 0 || y_dist == 0 {
					c3 = lib.Coordinate{c1.X + y_dist, c1.Y + x_dist}
					c4 = lib.Coordinate{c2.X + y_dist, c2.Y + x_dist}
				} else {
					c3 = lib.Coordinate{c1.X + y_dist, c1.Y - x_dist}
					c4 = lib.Coordinate{c2.X + y_dist, c2.Y - x_dist}
				}

				_, ok3 := coordinates[c3]
				_, ok4 := coordinates[c4]

				if ok3 && ok4 {
					count++
				}
			}
		}
	}

	return count / 4
}
