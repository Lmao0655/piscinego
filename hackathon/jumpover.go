package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}
	word := ""
	for i := 0; i < len(str); i++ {
		if i%3 == 2 {
			word = word + string(str[i])
		}
	}
	return word + "\n"
}
