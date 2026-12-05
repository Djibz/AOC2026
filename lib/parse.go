package lib

import (
	"bufio"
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
	X, Y uint
}

func Coordinates(filePath string, value rune) map[Coordinate]bool {
	coordinates := make(map[Coordinate]bool, 0)
	x := uint(0)
	for l := range Lines(filePath) {
		for y, r := range l {
			if r == value {
				coordinates[Coordinate{x, uint(y)}] = false
			}
		}
		x++
	}

	return coordinates
}
