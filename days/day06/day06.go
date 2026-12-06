package day06

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"fmt"
	"regexp"
	"strconv"
)

func init() {
	aoc.Register(6, aoc.Solution{Part1: part1, Part2: part2})
}

func constructInput(input string) map[int][]int {
	connections := make(map[int][]int)

	re, _ := regexp.Compile(`^(\d+)-((?:\d+,?)+)$`)
	re_list, _ := regexp.Compile(`(\d+)`)

	for line := range lib.Lines(input) {
		m := re.FindStringSubmatch(line)
		lm := re_list.FindAllStringSubmatch(m[2], -1)

		main, _ := strconv.Atoi(m[1])

		if _, ok := connections[main]; !ok {
			connections[main] = make([]int, 0)
		}

		for _, m := range lm {
			number, _ := strconv.Atoi(m[1])
			connections[main] = append(connections[main], number)

			if _, ok := connections[number]; !ok {
				connections[number] = make([]int, 0)
			}
			connections[number] = append(connections[number], main)
		}
	}

	return connections
}

func part1(input string) any {
	connections := constructInput(input)
	visited := make(map[int]bool)
	corner_distance := make(map[int][]int)
	corner_distance[0] = make([]int, 0)

	for k, nums := range connections {
		visited[k] = false
		if len(nums) == 2 {
			corner_distance[0] = append(corner_distance[0], k)
			visited[k] = true
		}
	}

	distance := 0
	for {
		corner_distance[distance+1] = make([]int, 0)
		added := false

		for _, id := range corner_distance[distance] {
			for _, sub_id := range connections[id] {
				if !visited[sub_id] {
					visited[sub_id] = true
					added = true
					corner_distance[distance+1] = append(corner_distance[distance+1], sub_id)
				}
			}
		}

		if !added {
			break
		}

		distance++
	}

	return corner_distance[distance][0]
}

func availableArround(place lib.Coordinate, matrix map[lib.Coordinate]int) []lib.Coordinate {
	arround := []lib.Coordinate{}

	east := lib.Coordinate{X: place.X + 1, Y: place.Y}
	west := lib.Coordinate{X: place.X - 1, Y: place.Y}
	north := lib.Coordinate{X: place.X, Y: place.Y + 1}
	south := lib.Coordinate{X: place.X, Y: place.Y - 1}
	if _, ok := matrix[east]; !ok {
		arround = append(arround, east)
	}
	if _, ok := matrix[west]; !ok {
		arround = append(arround, west)
	}
	if _, ok := matrix[north]; !ok {
		arround = append(arround, north)
	}
	if _, ok := matrix[south]; !ok {
		arround = append(arround, south)
	}

	return arround
}

func placedArround(place lib.Coordinate, matrix map[lib.Coordinate]int) []lib.Coordinate {
	arround := []lib.Coordinate{}

	east := lib.Coordinate{X: place.X + 1, Y: place.Y}
	west := lib.Coordinate{X: place.X - 1, Y: place.Y}
	north := lib.Coordinate{X: place.X, Y: place.Y + 1}
	south := lib.Coordinate{X: place.X, Y: place.Y - 1}
	if _, ok := matrix[east]; ok {
		arround = append(arround, east)
	}
	if _, ok := matrix[west]; ok {
		arround = append(arround, west)
	}
	if _, ok := matrix[north]; ok {
		arround = append(arround, north)
	}
	if _, ok := matrix[south]; ok {
		arround = append(arround, south)
	}

	return arround
}

func commonNeighbor(a int, b int, connections map[int][]int) bool {
	for _, id_a := range connections[a] {
		for _, id_b := range connections[b] {
			if id_a == id_b {
				return true
			}
		}
	}

	return false
}

func canBePlacedHere(id int, place lib.Coordinate, matrix map[lib.Coordinate]int, connections map[int][]int) bool {
	if place.X == 0 || place.Y == 0 {
		return len(connections) == 3
	}

	for _, placed := range placedArround(place, matrix) {
		is_neighbor := false
		for _, neighbor := range connections[id] {
			if neighbor == matrix[placed] {
				is_neighbor = true
			}
		}
		if !is_neighbor {
			return false
		}
	}

	return true
}

func part2(input string) any {
	connections := constructInput(input)
	matrix := make(map[lib.Coordinate]int)
	coordinates := make(map[int]lib.Coordinate)

	visited := make(map[int]bool)
	corner_distance := make(map[int][]int)
	corner_distance[0] = make([]int, 0)

	for k, nums := range connections {
		visited[k] = false
		if len(nums) == 2 {
			corner_distance[0] = append(corner_distance[0], k)
			visited[k] = true
			c := lib.Coordinate{X: 0, Y: 0}
			matrix[c] = k
			coordinates[k] = c

			break
		}
	}

	distance := 0
	for {
		corner_distance[distance+1] = make([]int, 0)
		added := false

		for i, id := range corner_distance[distance] {
			if i == 0 {
				var lowest_neighbor int = -1
				_, n_on_left := matrix[lib.Coordinate{X: coordinates[id].X - 1, Y: coordinates[id].Y}]
				if !n_on_left && (len(connections[id]) != 2 || len(matrix) == 1) {
					// placer en dessous
					new_place := lib.Coordinate{X: coordinates[id].X, Y: coordinates[id].Y + 1}

					for _, sub_id := range connections[id] {
						if _, ok := coordinates[sub_id]; !ok && len(connections[sub_id]) < 4 {
							lowest_neighbor = sub_id
						}
					}

					if lowest_neighbor == -1 {
						fmt.Println("NOOOOOOOON")
						continue
					}

					matrix[new_place] = lowest_neighbor
					coordinates[lowest_neighbor] = new_place
					corner_distance[distance+1] = append(corner_distance[distance+1], lowest_neighbor)
					added = true
				}
			}

			var last int = -1
			for _, sub_id := range connections[id] {
				if _, ok := coordinates[sub_id]; !ok {
					last = sub_id
				}
			}
			if last == -1 {
				continue
			}
			coord := lib.Coordinate{X: coordinates[id].X + 1, Y: coordinates[id].Y}
			matrix[coord] = last
			coordinates[last] = coord
			corner_distance[distance+1] = append(corner_distance[distance+1], last)
			added = true
		}

		if !added {
			break
		}

		distance++
	}

	// fmt.Println(coordinates[1])

	center := lib.Coordinate{X: 47, Y: 30}
	target2 := lib.Coordinate{X: 29, Y: 59}
	translation_x := center.X - coordinates[1].X
	translation_y := center.Y - coordinates[1].Y
	p2 := lib.Coordinate{X: coordinates[2].X + translation_x, Y: coordinates[2].Y + translation_y}

	num_rotation, mirror, found := 0, false, false
	for _, m := range []bool{false, true} {
		for r := range 4 {
			if transform(center, p2, r, m) == target2 {
				num_rotation, mirror, found = r, m, true
			}
		}
	}
	if !found {
		// fmt.Println("au secours")
	}
	// fmt.Println(num_rotation, mirror)

	// fmt.Println(center)
	// fmt.Println(transform(center, p2, num_rotation, mirror))
	// fmt.Println(transform(center, lib.Coordinate{X: coordinates[3].X + translation_x, Y: coordinates[3].Y + translation_y}, num_rotation, mirror))

	return transform(center, lib.Coordinate{X: coordinates[2026].X + translation_x, Y: coordinates[2026].Y + translation_y}, num_rotation, mirror)
}

func transform(center lib.Coordinate, coordinate lib.Coordinate, rotation int, mirror bool) lib.Coordinate {
	dist_x := coordinate.X - center.X
	dist_y := coordinate.Y - center.Y
	if mirror {
		dist_x, dist_y = dist_y, dist_x
	}
	for range rotation {
		dist_x, dist_y = -dist_y, dist_x
	}

	return lib.Coordinate{X: center.X + dist_x, Y: center.Y + dist_y}
}

// func part2(input string) any {
// 	connections := constructInput(input)
// 	matrix := make(map[lib.Coordinate]int)
// 	coordinates := make(map[int]lib.Coordinate)

// 	middle_distance := make(map[int][]int)

// 	middle_point, _ := part1(input).(int)
// 	middle_distance[0] = []int{middle_point}
// 	middle_coordinates := lib.Coordinate{X: 0, Y: 0}
// 	matrix[middle_coordinates] = middle_point
// 	coordinates[middle_point] = middle_coordinates

// 	distance := 0
// 	for {
// 		placed := false
// 		middle_distance[distance+1] = make([]int, 0)
// 		for _, id := range middle_distance[distance] {
// 			for _, sub_id := range connections[id] {
// 				if _, ok := coordinates[sub_id]; ok {
// 					continue
// 				}

// 				placed = true

// 				arround := availableArround(coordinates[id], matrix)
// 				placed_arround := placedArround(coordinates[id], matrix)
// 				available := len(arround)
// 				switch available {
// 				case 4:
// 					coordinates[sub_id] = arround[0]
// 					matrix[arround[0]] = sub_id
// 					middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)
// 				case 3:
// 					other := placed_arround[0]
// 					if commonNeighbor(matrix[other], sub_id, connections) {
// 						been_placed := false
// 						for _, coord := range arround {
// 							if canBePlacedHere(sub_id, coord, matrix, connections) {
// 								been_placed = true
// 								coordinates[sub_id] = coord
// 								matrix[coord] = sub_id
// 								middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)
// 								break
// 							}
// 						}
// 						if !been_placed {
// 							fmt.Print("GWOS Pwoblem 3")
// 						}
// 					} else {
// 						// find oposite
// 						var new_coord lib.Coordinate
// 						if coordinates[id].X == other.X {
// 							var operand int
// 							if coordinates[id].Y > other.Y {
// 								operand = 1
// 							} else {
// 								operand = -1
// 							}
// 							new_coord = lib.Coordinate{X: other.X, Y: coordinates[id].Y + operand}
// 						} else {
// 							var operand int
// 							if coordinates[id].X > other.X {
// 								operand = 1
// 							} else {
// 								operand = -1
// 							}
// 							new_coord = lib.Coordinate{X: coordinates[id].X + operand, Y: other.Y}
// 						}

// 						coordinates[sub_id] = new_coord
// 						matrix[new_coord] = sub_id
// 						middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)
// 					}
// 				case 2:
// 					var opposite lib.Coordinate
// 					if arround[0].X == arround[1].X || arround[0].Y == arround[1].Y {
// 						been_placed := false
// 						for _, coord := range arround {
// 							if canBePlacedHere(sub_id, coord, matrix, connections) {
// 								been_placed = true
// 								coordinates[sub_id] = coord
// 								matrix[coord] = sub_id
// 								middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)
// 								break
// 							}
// 						}
// 						if !been_placed {
// 							fmt.Println("GWOS Pwoblem 2")
// 						}
// 					} else if commonNeighbor(sub_id, matrix[placed_arround[0]], connections) {
// 						opposite = opositeOfFrom(placed_arround[1], coordinates[id])
// 					} else {
// 						opposite = opositeOfFrom(placed_arround[0], coordinates[id])
// 					}
// 					coordinates[sub_id] = opposite
// 					matrix[opposite] = sub_id
// 					middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)

// 				default: // 1
// 					fmt.Println(id, sub_id, arround)
// 					coordinates[sub_id] = arround[0]
// 					matrix[arround[0]] = sub_id
// 					middle_distance[distance+1] = append(middle_distance[distance+1], sub_id)
// 				}
// 			}
// 		}
// 		if !placed {
// 			break
// 		}
// 		distance++
// 	}

// 	fmt.Println(matrix)

// 	return 1
// }
