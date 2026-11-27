package main

import (
	"os"
	"strconv"
	"github.com/01-edu/z01"
)

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for r := 1; r <= y; r++ {
		line := make([]rune, x) // slice of runes
		for c := 1; c <= x; c++ {
			switch {
			// Corners
			case (r == 1 || r == y) && c == 1:
				line[c-1] = 'A'
			case (r == 1 || r == y) && c == x:
				line[c-1] = 'C'
			// Horizontal edges
			case r == 1 || r == y:
				line[c-1] = 'B'
			// Vertical edges
			case c == 1 || c == x:
				line[c-1] = 'B'
			// Interior
			default:
				line[c-1] = ' '
			}
		}
		// Print the line at once
		for _, char := range line {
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
	QuadD(x, y)
}
