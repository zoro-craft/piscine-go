package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil {
		return nil
	}
	k := l.Head
	for k.Next != nil {
		k = k.Next
	}
	return k.Data
}
