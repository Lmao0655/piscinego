package piscine

func TrimAtoi(s string) int {
	result := 0
	negative := 1
	sign := false
	for _, v := range s {
		if v >= '0' && v <= '9' {
			result = result*10 + int(v-'0')
			sign = true

		}
		if v == '-' && !sign {
			negative *= -1
		}

	}
	return result * negative
}
