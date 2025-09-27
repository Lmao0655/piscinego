package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	progPath := os.Args[0]
	runes := []rune(progPath)

	lastSlash := 0
	for i, v := range runes {
		if v == '/' {
			lastSlash = i
		}
	}

	name := runes[lastSlash+1:]
	for _, r := range name {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
