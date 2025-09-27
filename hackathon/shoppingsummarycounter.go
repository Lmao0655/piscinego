package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	var itemArr []string

	item := ""

	for _, ch := range str {
		if ch != ' ' {
			item += string(ch)
		} else {
			itemArr = append(itemArr, item)
			item = ""
		}
	}

	itemMap := make(map[string]int)

	for _, i := range itemArr {
		itemMap[i]++
	}
	itemMap[item]++
	return itemMap
}

// func ShoppingSummaryCounter(str string) map[string]int {
// 	counts := make(map[string]int)
// 	word := []rune{}

// 	for _, ch := range str {
// 		if ch == ' ' {
// 			if len(word) > 0 {
// 				counts[string(word)]++
// 				word = word[:0] // сброс буфера
// 			}
// 			continue
// 		}
// 		if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
// 			word = append(word, ch)
// 		}
// 	}

// 	if len(word) > 0 {
// 		counts[string(word)]++
// 	}
// 	return counts
// }
