package piscine

func BasicAtoi2(s string) int {
	num := 0
	for i := 0; i < len(s); i++ {
		char := s[i]
		if char < '0' || char > '9' {
			return 0
		}
		num = num*10 + int(char-'0')
	}
	return num
}
