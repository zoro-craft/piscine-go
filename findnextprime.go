package main

import (
	"fmt"
)

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	isPrime := false
	for i := nb; !isPrime; i++ {
		temp := true
		for j := 2; j < nb; j++ {
			if i%j == 0 {
				temp = false
			}
		}
		if temp {
			return i
		}
	}
	return 10
}

func main() {
	fmt.Println(FindNextPrime(69970))
	fmt.Println(FindNextPrime(4))
}
