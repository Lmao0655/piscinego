package piscine

func Split(s, sep string) []string {
	str := []string{}
	lensep := len(sep)
	start := 0
	for i := start; i < len(s); i++ {
		if i+lensep <= len(s) {
			if s[i:i+lensep] == sep {
				if start < i {
					str = append(str, s[start:i])
					start = i + lensep
				}
			}
		}
	}
	str = append(str, s[start:])
	return str
}
