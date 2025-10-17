package piscine

func AppendRange(min, max int) []int {
	if max <= min {
		return nil
	}
	numSLice := []int{}
	for i := min; i < max; i++ {
		numSLice = append(numSLice, i)
	}
	return numSLice
}
