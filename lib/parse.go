package lib

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"os"
)

func UniqueLine(file_path string) string {
	r, _ := os.Open(file_path)
	sc := bufio.NewScanner(r)
	sc.Scan()
	return sc.Text()
}

func Lines(file_path string) iter.Seq2[string, error] {
	r, _ := os.Open(file_path)

	return func(yield func(string, error) bool) {
		sc := bufio.NewScanner(r)
		for sc.Scan() {
			if !yield(sc.Text(), nil) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			yield("", err)
		}
	}
}

func Letters(filePath string) iter.Seq2[rune, error] {
	return func(yield func(rune, error) bool) {
		f, err := os.Open(filePath)
		if err != nil {
			yield(0, err)
			return
		}
		defer f.Close()

		r := bufio.NewReader(f)
		for {
			c, _, err := r.ReadRune()
			if err == io.EOF {
				return // fichier fini (ou vide) sans '\n'
			}
			if err != nil {
				yield(0, err)
				return
			}
			if c == '\r' {
				continue
			}
			if c == '\n' {
				return
			}
			if !yield(c, nil) {
				return
			}
		}
	}
}

func BooleanMatrix(filePath string, truthly rune) [][]bool {
	matrix := make([][]bool, 0)

	x := 0
	for l := range Lines(filePath) {
		matrix = append(matrix, make([]bool, len(l)))
		for y, r := range l {
			if r == truthly {
				matrix[x][y] = true
			}
		}
		x++
	}

	return matrix
}

type Coordinate struct {
	X, Y int
}

func Coordinates(filePath string, value rune) map[Coordinate]bool {
	coordinates := make(map[Coordinate]bool, 0)
	x := int(0)
	for l := range Lines(filePath) {
		for y, r := range l {
			if r == value {
				coordinates[Coordinate{x, int(y)}] = false
			}
		}
		x++
	}

	return coordinates
}

func CoordinatesFiltered(filePath string, blacklist rune) (map[Coordinate]rune, int, int) {
	coordinates := make(map[Coordinate]rune, 0)
	length := 0

	x := int(0)
	for l := range Lines(filePath) {
		for y, r := range l {
			if r != blacklist {
				coordinates[Coordinate{x, int(y)}] = r
			}
			if y > length {
				length = y
			}
		}
		x++
	}

	return coordinates, x, length + 1
}

func DisplayCoordinates(coordinates map[Coordinate]rune) {
	height := 0
	length := 0
	for c := range coordinates {
		if c.X > height {
			height = c.X
		}
		if c.Y > length {
			length = c.Y
		}
	}

	for x := range height + 1 {
		for y := range length + 1 {
			if c, ok := coordinates[Coordinate{x, y}]; ok {
				fmt.Print(string(c))
			} else {
				fmt.Print("·")
			}
		}
		fmt.Println()
	}
}
