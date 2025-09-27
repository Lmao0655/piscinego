package piscine

func Map(f func(int) bool, a []int) []bool {
	m := make([]bool, 0)
	for _, value := range a {
		m = append(m, f(value))
	}
	return m
}
