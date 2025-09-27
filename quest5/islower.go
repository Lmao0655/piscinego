package piscine

func IsLower(s string) bool {
	check := true
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 'a' && s[i] <= 'z') {
			check = false
		}
	}
	return check
}
