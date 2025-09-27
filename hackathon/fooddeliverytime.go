package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var burger food = food{15}
	var chips food = food{10}
	var nuggets food = food{12}

	if order == "burger" {
		return burger.preptime
	}
	if order == "chips" {
		return chips.preptime
	}
	if order == "nuggets" {
		return nuggets.preptime
	}
	return 404
}
