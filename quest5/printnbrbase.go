// package piscine

// import "github.com/01-edu/z01"

// func CheckBase(base string) bool {
// 	if len(base) < 2 {
// 		return false
// 	}
// 	for _, r := range base {
// 		if r == '+' || r == '-' {
// 			return false
// 		}
// 	}
// 	for i, r1 := range base {
// 		for j, r2 := range base {
// 			if i != j && r1 == r2 {
// 				return false
// 			}
// 		}
// 	}
// 	return true
// }

// func Convert(num, lenbase int) []int {
// 	b := []int{}
// 	for num > 0 {
// 		remain := num % lenbase
// 		num = num / lenbase
// 		b = append([]int{remain}, b...)
// 	}
// 	return b
// }

// func PrintNbrBase(nbr int, base string) {
// 	check := CheckBase(base)
// 	if !check {
// 		z01.PrintRune('N')
// 		z01.PrintRune('V')
// 		return
// 	}
// 	if nbr == 0 {
// 		z01.PrintRune(rune(base[0]))
// 		return
// 	}
// 	if nbr < 0 {
// 		nbr *= -1
// 		z01.PrintRune('-')
// 	}
// 	digits := Convert(nbr, len(base))
// 	for _, d := range digits {
// 		z01.PrintRune(rune(base[d]))
// 	}
// }

package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	baseArr := []rune(base)
	lenBase := len(baseArr)
	result := []rune{}
	temp := nbr
	if len(baseArr) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for _, r := range baseArr {
		if r == '+' || r == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
	}
	for i := 0; i < len(baseArr); i++ {
		for j := i + 1; j < len(baseArr); j++ {
			if baseArr[i] == baseArr[j] {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}
	if nbr == 0 {
		z01.PrintRune(baseArr[0])
		return
	}
	if temp < 0 {
		z01.PrintRune('-')
	}
	for temp != 0 {
		idx := temp % lenBase
		if idx < 0 {
			idx = -idx
		}
		result = append(result, baseArr[idx])
		temp = temp / lenBase
	}
	for i := len(result) - 1; i >= 0; i-- {
		z01.PrintRune(result[i])
	}
}
