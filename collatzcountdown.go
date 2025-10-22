package piscine

func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}
	counter := 0
	for start > 1 {
		counter++
		if start%2 == 0 {
			start = start / 2
		} else {
			start = start*3 + 1
		}
	}
	return counter
}
