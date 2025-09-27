package piscine

// func Compare(a, b int) int {
// 	if a > b {
// 		return 1
// 	} else if a < b {
// 		return -1
// 	} else {
// 		return 0
// 	}
// }

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 3 {
		return true
	}

	isAsc := true
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) > 0 {
			isAsc = false
			break
		}
	}

	isDesc := true
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) < 0 {
			isDesc = false
			break
		}
	}
	return isAsc || isDesc
}
