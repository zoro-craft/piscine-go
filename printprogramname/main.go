package main

import (
	"github.com/01-edu/z01" //z01.PrintRune
	"os"                    //os.Args
)

func main() {
	fileName := os.Args[0]
	for _, char := range fileName {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}
