package piscine

func ListSize(l *List) int {
	counter := 0
	it := l.Head
	for it != nil {
		counter++
		it = it.Next
	}
	return counter
}
