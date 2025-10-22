package piscine

func Unmatch(a []int) int {

	for _, num1 := range a {
		counter := 0
		for _, num2 := range a {
			if num1 == num2 {
				counter++
			}
			if counter > 2 {
				break
			}
		}
		if counter < 2 {
			return num1
		}
	}
	return -1
}
