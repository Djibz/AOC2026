package lib

import (
	"bufio"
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
