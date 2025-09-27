package piscine

func AlphaCount(s string) int {
	a := []rune(s)
	var count int
	for i := range a {
		if a[i] >= 'A' && a[i] <= 'Z' || a[i] >= 'a' && a[i] <= 'z' {
			count++
		}
	}

	return count
}
