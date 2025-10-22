package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)
	//collect words
	words := []string{}
	temp := []rune{}
	for _, char := range str {
		if char > 32 && char < 127 {
			temp = append(temp, char)
		} else if len(temp) != 0 {
			words = append(words, string(temp))
			temp = []rune{}
		}
	}
	if len(temp) != 0 {
		words = append(words, string(temp))
	}
	for _, word := range words {
		summary[word]++
	}
	return summary
}
