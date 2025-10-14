package piscine

func FindNextPrime(nb int) int {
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
