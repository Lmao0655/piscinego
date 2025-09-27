package piscine

func Index(s string, toFind string) int {
	match := -1
	for i := 0; i < len(s)-len(toFind); i++ {
		if s[i:i+len(toFind)] == toFind {
			return i
		}
	}

	return match
}
