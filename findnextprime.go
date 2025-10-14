package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}

	for i := nb; true; i++ {
		isPrime := true
		for j := 2; j < i; j++ {
			if i%j == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			return i
		}
	}
	return 10
}
