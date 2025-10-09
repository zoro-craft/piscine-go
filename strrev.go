package piscine

func StrRev(s string) string {
	newStr := ""
	for i := len(s) - 1; i <= 0; i-- {
		char := s[i]
		newStr += string(char)
	}
	return newStr
}
