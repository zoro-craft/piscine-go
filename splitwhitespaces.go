package piscine

func SplitWhiteSpaces(s string) []string {
	slice := []string{}
	temp := ""
	for _, char := range s {
		if char == ' ' || char == '\t' || char == '\n' {
			if temp != "" {
				slice = append(slice, temp)
				temp = ""
			}
		} else {
			temp += string(char)
		}
	}
	if temp != "" {
		slice = append(slice, temp)
		temp = ""
	}
	return slice
}
