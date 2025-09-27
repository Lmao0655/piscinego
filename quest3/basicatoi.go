package piscine

func BasicAtoi(s string) int {
	result := 0
	if len(s) == 0 {
		return 0
	}
	for _, r := range s {
		digit := r - '0'
		result = result*10 + int(digit)
	}
	return result
}
