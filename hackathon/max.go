package piscine

func Max(a []int) int {
	maxInt := 0
	for _, num := range a {
		if maxInt < num {
			maxInt = num
		}
	}
	return maxInt
}
