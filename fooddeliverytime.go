package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	meal := food{}
	switch order {
	case "burger":
		meal.preptime = 15
	case "chips":
		meal.preptime = 10
	case "nuggets":
		meal.preptime = 12
	default:
		return 404
	}
	return meal.preptime
}
