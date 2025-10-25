package piscine

func Any(f func(string) bool, a []string) bool {
	isTrue := false
	for _, str := range a {
		if f(str) {
			isTrue = true
			break
		}
	}
	return isTrue
}
