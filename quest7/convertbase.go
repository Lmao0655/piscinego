package piscine

func indexOf(ch rune, base string) int {
	for i, r := range base {
		if r == ch {
			return i
		}
	}
	return -1
}

func toDecimal(nbr, base string) int {
	resultInt := 0
	b := len(base)

	for _, ch := range nbr {
		digit := indexOf(ch, base)
		resultInt = resultInt*b + digit
	}
	return resultInt
}

func fromDecimal(nbr int, base string) string {
	if nbr == 0 {
		return string(base[0])
	}

	resultStr := ""
	b := len(base)

	for nbr > 0 {
		remain := nbr % b
		resultStr = string(base[remain]) + resultStr
		nbr = nbr / b
	}
	return resultStr
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	dec := toDecimal(nbr, baseFrom)
	return fromDecimal(dec, baseTo)
}
