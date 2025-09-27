package piscine

func ActiveBits(n int) int {
	if n == 0 {
		return 0
	}
	count := 0
	bits := ""
	for n > 0 {
		if n%2 == 0 {
			bits = "0" + bits
		} else {
			bits = "1" + bits
		}
		n /= 2
	}

	for _, r := range bits {
		if r == '1' {
			count++
		}
	}
	return count
}
