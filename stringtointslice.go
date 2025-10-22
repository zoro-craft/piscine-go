package piscine

func StringToIntSlice(str string) []int {
	intSLice := []int{}
	for _, char := range str {
		intSLice = append(intSLice, int(char))
	}
	return intSLice
}
