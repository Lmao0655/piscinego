package main

import (
	"os"

	"github.com/01-edu/z01"
)

func StringToInt(s string) int {
	num := 0
	for _, j := range s {
		if j >= '0' && j <= '9' {
			num = num*10 + int(j-'0')
		} else {
			return 0
		}
	}
	return num
}

func main() {
	start := 1
	upper := false
	printed := false

	if len(os.Args) > 1 && os.Args[1] == "--upper" {
		start = 2
		upper = true
	}
	for i := start; i < len(os.Args); i++ {
		arg := os.Args[i]
		num := StringToInt(arg)

		if num >= 1 && num <= 26 {
			if !upper {
				printed = true
				z01.PrintRune(rune(num + 96))
			} else {
				printed = true
				z01.PrintRune(rune(num + 64))
			}
		} else {
			printed = true
			z01.PrintRune(' ')
		}
	}
	if printed {
		z01.PrintRune('\n')
	}
}
