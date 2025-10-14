package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	
	for i := nb; i++ {  // This is problematic!
		isPrime := true
		for j := 2; j < i; j++ {
			if i%j == 0 {
				isPrime = false 
				break
			}
		}
		if isPrime {
			return i  // Return the first prime found
		}
	}
	return 10  // A default return, never reached
}
