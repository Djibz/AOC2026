package lib

import (
	"bufio"
	"io"
	"iter"
	"os"
)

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
