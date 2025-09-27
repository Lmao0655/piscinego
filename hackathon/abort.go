package piscine

func Abort(a, b, c, d, e int) int {
	m := []int{a, b, c, d, e}
	for i := 0; i < len(m)-1; i++ {
		for j := 0; j < len(m)-i-1; j++ {
			if m[j] > m[j+1] {
				m[j], m[j+1] = m[j+1], m[j]
			}
		}
	}
	return m[2]
}
