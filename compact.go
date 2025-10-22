package piscine

func Compact(ptr *[]string) int {
	newSLice := []string{}
	for _, str := range *ptr {
		if str != "" {
			newSLice = append(newSLice, str)
		}
	}
	*ptr = newSLice
	return len(*ptr)
}
