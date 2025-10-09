package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	for i:= 0 ; i < len(str) ; i++ {
		char = rune(str[i])
		z01.PrintRune(char)
	}
}
