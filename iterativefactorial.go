package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		return 0
	}
	num := 1
	for i := 2; i <= nb; i++ {
		num *= i
	}
	return num
}
