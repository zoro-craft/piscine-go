package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	isUpperCase := false
	numArgs := []int{}
	for _, arg := range args {
		if arg == "--upper" {
			isUpperCase = true
			continue
		}
		num := 0
		for _, char := range arg {
			num = num*10 + int(char-'0')
		}
		numArgs = append(numArgs, num)
	}
	alphabet1 := []rune{}
	for i := 'a'; i <= 'z'; i++ {
		alphabet1 = append(alphabet1, rune(i))
	}
	alphabet2 := []rune{}
	for i := 'A'; i <= 'Z'; i++ {
		alphabet2 = append(alphabet2, rune(i))
	}
	var alphabet []rune
	if isUpperCase {
		alphabet = alphabet2
	} else {
		alphabet = alphabet1
	}
	for _, num := range numArgs {
		if num >= 1 && num <= 26 {
			z01.PrintRune(alphabet[num-1])
		} else {
			z01.PrintRune(' ')
		}
	}
	if len(args) > 0 {
		z01.PrintRune('\n')
	}
}
