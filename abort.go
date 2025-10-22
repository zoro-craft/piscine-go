package piscine

func Abort(a, b, c, d, e int) int {
	sortedNumbers := []int{a, b, c, d, e}
	for i := 0; i < len(sortedNumbers)-1; i++ {
		for j := i + 1; j <= len(sortedNumbers)-1; j++ {
			if sortedNumbers[j] > sortedNumbers[i] {
				sortedNumbers[i], sortedNumbers[j] = sortedNumbers[j], sortedNumbers[i]
			}
		}
	}
	return sortedNumbers[2]
}
