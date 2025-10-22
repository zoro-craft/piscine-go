package piscine

func Join(strs []string, sep string) string {
	newStr := ""
	isFirst := true
	for _, str := range strs {
		if !isFirst {
			newStr += sep
		}
		newStr += str
		isFirst = false
	}
	return newStr
}
