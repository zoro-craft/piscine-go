package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	//convert to runeSLice
	runeArgs := []rune{}
	for _, arg := range args {
		runeArgs = append(runeArgs, rune(arg[0]))
	}
	//sort
	for i := 0; i < len(runeArgs)-1; i++ {
		for j := i + 1; j <= len(runeArgs)-1; j++ {
			if runeArgs[i] > runeArgs[j] {
				runeArgs[i], runeArgs[j] = runeArgs[j], runeArgs[i]
			}
		}
	}
	//print
	for _, char := range runeArgs {
		z01.PrintRune(char)
		z01.PrintRune('\n')
	}
}
