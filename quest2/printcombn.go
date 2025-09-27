package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	comb := make([]int, n)
	for i := 0; i < n; i++ {
		comb[i] = i
	}
	for {
		for i := 0; i < n; i++ {
			z01.PrintRune('0' + rune(comb[i]))
		}

		i := n - 1
		for i >= 0 && comb[i] == 9-(n-1-i) {
			i--
		}
		if i < 0 {
			break
		}

		z01.PrintRune(',')
		z01.PrintRune(' ')

		comb[i]++
		for j := i + 1; j < n; j++ {
			comb[j] = comb[j-1] + 1
		}
	}
	z01.PrintRune('\n')
}
