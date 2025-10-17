package piscine

func MakeRange(min, max int) []int {
	if max <= min {
		return nil
	}
	slice := make([]int, max-min)
	id := 0
	for i := min; i < max; i++ {
		slice[id] = i
		id++
	}
	return slice
}
