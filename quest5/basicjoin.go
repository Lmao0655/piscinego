package piscine

func BasicJoin(elems []string) string {
	var result string
	for _, v := range elems {
		result += v
	}
	return result
}
