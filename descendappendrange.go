package piscine

func DescendAppendRange(max, min int) []int {
	intsSlice := []int{}
	for i := max; i > min; i-- {
		intsSlice = append(intsSlice, i)
	}
	return intsSlice
}
