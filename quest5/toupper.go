package piscine

func ToUpper(s string) string {
	s2 := make([]rune, 0)
	for _, v := range s {
		if v >= 97 && v <= 122 {
			v = v - 32
		}
		s2 = append(s2, v)
	}
	return string(s2)
}
