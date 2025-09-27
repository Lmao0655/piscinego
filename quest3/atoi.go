package piscine

func Atoi(s string) int {
	startIndex := 0
	result := 0
	sign := 1
	if len(s) == 0 {
		return 0
	}

	if len(s) > 1 && (s[0] == '+' || s[0] == '-') && (s[1] == '+' || s[1] == '-') {
		return 0
	}

	if s[0] == '-' {
		sign = -1
		startIndex = 1
	} else if s[0] == '+' {
		startIndex = 1
	}
	for i := startIndex; i < len(s); i++ {
		r := s[i]
		if r < '0' || r > '9' {
			return 0
		}
		digit := r - '0'
		result = result*10 + int(digit)
	}
	return result * sign
}
