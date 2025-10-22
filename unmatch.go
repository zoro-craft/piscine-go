package piscine

func Unmatch(a []int) int {
	for _, num1 := range a {
		counter := 0
		for _, num2 := range a {
			if num1 == num2 {
				counter++
			}
		}
		if counter >= 2 && counter%2 == 0 {
			continue
		} else {
			return num1
		}
	}
	return -1
}
