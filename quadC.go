package main

import (
	"os"
	"strconv"
	"github.com/01-edu/z01"
)

func QuadC(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for r := 1; r <= y; r++ {
		for c := 1; c <= x; c++ {
			var char rune
			isFirstRow := r == 1
			isLastRow := r == y
			isFirstCol := c == 1
			isLastCol := c == x

			if isFirstRow && isFirstCol {
				char = 'A'
			} else if isFirstRow && isLastCol {
				char = 'A'
			} else if isLastRow && isFirstCol {
				char = 'C'
			} else if isLastRow && isLastCol {
				char = 'C'
			} else if isFirstRow || isLastRow {
				char = 'B'
			} else if isFirstCol || isLastCol {
				char = 'B'
			} else {
				char = ' '
			}
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}

func main() {
	if len(os.Args) != 3 {
		return
	}
	x, err1 := strconv.Atoi(os.Args[1])
	y, err2 := strconv.Atoi(os.Args[2])
	if err1 != nil || err2 != nil {
		return
	}
	QuadC(x, y)
}
