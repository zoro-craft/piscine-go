package piscine

func ListPushFront(l *List, data interface{}) {
	nodeK := &NodeL{Data: data, Next: nil}
	if l.Head == nil {
		l.Head = nodeK
		l.Tail = nodeK
		return
	}
	nodeK.Next = l.Head
	l.Head = nodeK
}
