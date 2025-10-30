package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	nodelist := &NodeL{Data: data, Next: nil}
	if l.Head == nil {
		l.Head = nodelist
		l.Tail = nodelist
		return
	}
	l.Tail.Next = nodelist
	l.Tail = nodelist
}
