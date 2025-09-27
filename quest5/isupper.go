package piscine

func IsUpper(s string) bool {
	check := true
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 'A' && s[i] <= 'Z') {
			check = false
		}
	}
	return check
}
