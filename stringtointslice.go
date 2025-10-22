package piscine

func StringToIntSlice(str string) []int {
	if str == "" {
		return []int(nil)
	}
	intSLice := []int{}
	for _, char := range str {
		intSLice = append(intSLice, int(char))
	}
	return intSLice
}
