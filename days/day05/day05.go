package day05

import (
	"aoc2026/aoc"
	"aoc2026/lib"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

func init() {
	aoc.Register(5, aoc.Solution{Part1: part1, Part2: part2})
}

type button interface {
	press(number int) int
}

type numberButton struct {
	number int
}
type mulButton struct {
	number int
}
type divButton struct {
	number int
}
type transButton struct {
	from string
	to   string
}
type octButton struct {
}
type bkspButton struct {
}

func (b numberButton) press(number int) int {
	return b.number + number*10
}
func (b mulButton) press(number int) int {
	return b.number * number
}
func (b divButton) press(number int) int {
	return int(math.Floor(float64(number) / float64(b.number)))
}
func (b transButton) press(number int) int {
	n, _ := strconv.Atoi(strings.Replace(strconv.Itoa(number), b.from, b.to, -1))
	return n
}
func (b octButton) press(number int) int {
	n, _ := strconv.Atoi(big.NewInt(int64(number)).Text(8))
	return n
}
func (b bkspButton) press(number int) int {
	sn := strconv.Itoa(number)
	n, _ := strconv.Atoi(sn[:len(sn)-1])
	return n
}

func parseButtons(line string) []button {
	numbers_regex, _ := regexp.Compile(`\[(\d+)\]`)
	mult_regex, _ := regexp.Compile(`\[\*(\d+)\]`)
	div_regex, _ := regexp.Compile(`\[/(\d+)\]`)
	trans_regex, _ := regexp.Compile(`\[(\d+)->(\d+)\]`)
	oct_regex, _ := regexp.Compile(`\[oct\]`)
	bksp_regex, _ := regexp.Compile(`\[bksp\]`)

	buttons := make([]button, 0)

	for _, m := range numbers_regex.FindAllStringSubmatch(line, -1) {
		n, _ := strconv.Atoi(m[1])
		buttons = append(buttons, numberButton{n})
	}
	for _, m := range mult_regex.FindAllStringSubmatch(line, -1) {
		n, _ := strconv.Atoi(m[1])
		buttons = append(buttons, mulButton{n})
	}
	for _, m := range div_regex.FindAllStringSubmatch(line, -1) {
		n, _ := strconv.Atoi(m[1])
		buttons = append(buttons, divButton{n})
	}
	for _, m := range trans_regex.FindAllStringSubmatch(line, -1) {
		buttons = append(buttons, transButton{m[1], m[2]})
	}
	for range oct_regex.FindAllStringSubmatch(line, -1) {
		buttons = append(buttons, octButton{})
	}
	for range bksp_regex.FindAllStringSubmatch(line, -1) {
		buttons = append(buttons, bkspButton{})
	}

	return buttons
}

func pressAll(buttons []button, number int, remaining int, obtained map[int]bool) {
	obtained[number] = true

	if remaining == 0 {
		return
	}

	for _, button := range buttons {
		pressAll(buttons, button.press(number), remaining-1, obtained)
	}
}

func pressAllUnlimited(buttons []button, number int, obtained map[int]bool) {
	_, already := obtained[number]

	if already {
		return
	}

	if len(strconv.Itoa(number)) > 4 {
		return
	}

	obtained[number] = true

	for _, button := range buttons {
		pressAllUnlimited(buttons, button.press(number), obtained)
	}
}

func part1(input string) any {
	buttons := parseButtons(lib.UniqueLine(input))

	obtained := make(map[int]bool)
	pressAll(buttons, 0, 3, obtained)

	total := 0
	for number := range obtained {
		total += number
	}

	return total
}

func part2(input string) any {
	buttons := parseButtons(lib.UniqueLine(input))

	obtained := make(map[int]bool)
	pressAllUnlimited(buttons, 0, obtained)

	total := 0
	for number := range obtained {
		total += number
	}

	return total
}
