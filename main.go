package main

import (
	"aoc2026/aoc"
	_ "aoc2026/days/day01"
	_ "aoc2026/days/day02"
	_ "aoc2026/days/day03"
	_ "aoc2026/days/day04"
	_ "aoc2026/days/day05"
	_ "aoc2026/days/day06"
	_ "aoc2026/days/day07"
	_ "aoc2026/days/day08"
	_ "aoc2026/days/day09"
	_ "aoc2026/days/day10"
	_ "aoc2026/days/day11"
	_ "aoc2026/days/day12"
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
	var total time.Duration
	for _, d := range days {
		s, _ := aoc.Get(d)
		//raw, _ := os.ReadFile(fmt.Sprintf("inputs/%02d.txt", d))
		//input := strings.TrimRight(string(raw), "\n")
		total += run(d, 1, s.Part1, fmt.Sprintf("inputs/%02d.txt", d))
		total += run(d, 2, s.Part2, fmt.Sprintf("inputs/%02d.txt", d))
	}
	fmt.Printf("Total : %s\n", total)
}

func run(day, part int, f func(string) any, input string) time.Duration {
	start := time.Now()
	res := f(input)
	elapsed := time.Since(start)
	fmt.Printf("J%02d P%d : %v (%s)\n", day, part, res, elapsed)
	return elapsed
}
