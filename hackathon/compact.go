package piscine

func Compact(ptr *[]string) int {
	var result []string
	OriginalSlice := *ptr

	for _, v := range OriginalSlice {
		if v != "" {
			result = append(result, v)
		}
	}
	*ptr = result

	return len(result)
}
