package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListSize(l *List) int {
	counter := 0
	it := l.Head
	for it != nil {
		counter++
		it = it.Next
	}
	return counter
}