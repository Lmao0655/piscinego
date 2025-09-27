package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	s := make([]int, max-min)
	for i := range s {
		s[i] = i + min
	}
	return s
}
