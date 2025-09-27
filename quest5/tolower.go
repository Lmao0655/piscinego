package piscine

func ToLower(s string) string {
	s2 := make([]rune, 0)
	for _, v := range s {
		if v >= 65 && v <= 90 {
			v = v + 32
		}
		s2 = append(s2, v)
	}
	return string(s2)
}
