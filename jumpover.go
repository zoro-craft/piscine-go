package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}
	newStr := ""
	counter := 0
	for _, char := range str {
		counter++
		if counter == 3 {
			counter = 0
			newStr += string(char)
		}
	}
	return newStr + "\n"
}
