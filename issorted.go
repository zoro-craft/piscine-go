package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 0; i < len(a)-1; i++ {
		asc := true
		desc := true
		if f(a[i], a[i+1]) < 0 {
			asc = false
		}
		if f(a[i], a[i+1]) > 0 {
			desc = false
		}
	}
	if desc || asc {
		return true
	} else {
		return false
	}
}
