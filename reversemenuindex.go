package piscine

func ReverseMenuIndex(menu []string) []string {
	newSLice := make([]string, len(menu))
	j := 0
	for i := len(menu) - 1; i >= 0; i-- {
		newSLice[j] = menu[i]
		j++
	}
	return newSLice
}
