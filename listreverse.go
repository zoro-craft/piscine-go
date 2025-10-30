Headpackage piscine

func ListReverse(l *List) {
	var pre *NodeL
	curr := l.Head
	l.Tail = l.Head
	for curr != nil {
		nex := curr.Next
		curr.Next = pre
		pre = curr
		curr = nex
	}
	l.Head = pre
}