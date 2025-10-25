package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	if f(a[0], a[1]) < 0 {
		return true
	}
	return false
}
