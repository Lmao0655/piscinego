package piscine

func Capitalize(s string) string {
	runes := []rune{}
	firstLetter := true
	for _, v := range s {
		if v >= 'a' && v <= 'z' {
			if firstLetter {
				runes = append(runes, v-32)
				firstLetter = false
			} else {
				runes = append(runes, v)
			}
		}

		if v >= 'A' && v <= 'Z' {
			if firstLetter {
				runes = append(runes, v)
				firstLetter = false
			} else {
				runes = append(runes, v+32)
			}
		}

		if v >= '0' && v <= '9' {
			runes = append(runes, v)
			firstLetter = false
		}

		if !(v >= 'a' && v <= 'z') && !(v >= 'A' && v <= 'Z') && !(v >= '0' && v <= '9') {
			runes = append(runes, v)
			firstLetter = true
		}
	}
	return string(runes)
}
