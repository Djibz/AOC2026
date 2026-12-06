package main

import (
	"aoc2026/aoc"
	_ "aoc2026/days/day01"
	_ "aoc2026/days/day02"
	_ "aoc2026/days/day03"
	_ "aoc2026/days/day04"
	_ "aoc2026/days/day05"
	_ "aoc2026/days/day06"
	"flag"
	"fmt"
	"time"
)

func main() {
	day := flag.Int("day", 0, "jour à lancer (0 = tous)")
	flag.Parse()

	days := aoc.Days()
	if *day != 0 {
		days = []int{*day}
	}
	for _, d := range days {
		s, _ := aoc.Get(d)
		//raw, _ := os.ReadFile(fmt.Sprintf("inputs/%02d.txt", d))
		//input := strings.TrimRight(string(raw), "\n")
		run(d, 1, s.Part1, fmt.Sprintf("inputs/%02d.txt", d))
		run(d, 2, s.Part2, fmt.Sprintf("inputs/%02d.txt", d))
	}
}

func run(day, part int, f func(string) any, input string) {
	start := time.Now()
	fmt.Printf("J%02d P%d : %v (%s)\n", day, part, f(input), time.Since(start))
}
