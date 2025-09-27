package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Output\n"
	}

	out := make([]byte, 0, len(str)+1)
	j := 0
	for i := 0; i < len(str); i++ {
		if j < 5 && str[i] == ' ' {
			continue
		}
		if j == 5 {
			if i != len(str)-1 && str[i+1] == ' ' {
				continue
			}
			if i == len(str)-1 {
				break
			}
			out = append(out, ' ')
			j = 0
			continue
		}
		out = append(out, str[i])
		j++
	}
	out = append(out, '\n')
	return string(out)
}
