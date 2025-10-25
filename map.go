package piscine

func Map(f func(int) bool, a []int) []bool {
	boolSlice := []bool{}
	for _, num := range a {
		result := f(num)
		boolSlice = append(boolSlice, result)
	}
	return boolSlice
}
