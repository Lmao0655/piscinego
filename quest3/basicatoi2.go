package piscine

func BasicAtoi2(s string) int {
	result := 0

	if len(s) == 0 {
		return 0
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		} else {
			digit := r - '0'
			result = result*10 + int(digit)
		}
	}
	return result
}
