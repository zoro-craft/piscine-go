package main

import (
	"github.com/01-edu/z01"

	"os"
)

func main() {
	fileName := os.Args[0]
	if fileName[0] == '.' && fileName[1] == '/' {
		fileName = fileName[2:]
	}
	for _, char := range fileName {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}
