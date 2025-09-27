package piscine

func SplitWhiteSpaces(s string) []string {
	str := []string{}
	start := 0
	end := 0
	for i := start; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' || s[i] == '\n' {
			end = i
			if start < end {
				str = append(str, s[start:end])
			}
			start = i + 1
		}
		if i == len(s)-1 {
			str = append(str, s[start:])
		}
	}
	return str
}
