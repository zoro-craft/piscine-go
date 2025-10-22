package main

import (
	"fmt" //fmt.Println
	"os"  //os.Args
)

func main() {
	if len(os.Args) == 1 {
		return
	}
	args := os.Args[1:]
	strs := []string{"01", "galaxy", "galaxy 01"}
	for _, arg := range args {
		for _, str := range strs {
			if arg == str {
				fmt.Println("Alert!!!")
			}
		}
	}
}
