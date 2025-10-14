package piscine

func FindNextPrime(nb int) int {
	if nb < 2 {
		return false
	}
	isPrime := false
	for i := nb; !isPrime; i++ {
		temp := true
		for j := 2; i < nb; j++ {
			if i%j == 0 {
				temp = false
			}
		}
		if !temp {
			return true
		}
	}
	return false
}
