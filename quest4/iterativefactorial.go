package piscine

func IterativeFactorial(nb int) int {
	factorial := 1
	if nb < 0 || nb > 20 {
		factorial = 0
		return factorial
	}
	s := make([]int, nb)

	for i := 0; i < nb; i++ {
		s[i] = i + 1
	}
	for j := range s {
		factorial *= s[j]
	}
	return factorial
}
