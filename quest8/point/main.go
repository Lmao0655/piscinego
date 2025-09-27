package main

import "github.com/01-edu/z01"

type point struct {
	X int
	Y int
}

func printNbr(n int) {
	digits := []rune{48, 49, 50, 51, 52, 53, 54, 55, 56, 57}
	if n >= 10 {
		printNbr(n / 10)
	}
	z01.PrintRune(digits[n%10])
}

func printRunes(runes []rune) {
	for _, r := range runes {
		z01.PrintRune(r)
	}
}

func setPoint(ptr *point) {
	ptr.X = 42
	ptr.Y = 21
}

func main() {
	points := &point{}
	setPoint(points)
	printRunes([]rune{'x', ' ', '=', ' '})
	printNbr(points.X)
	printRunes([]rune{',', ' ', 'y', ' ', '=', ' '})
	printNbr(points.Y)
	z01.PrintRune('\n')
}
