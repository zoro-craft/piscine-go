package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	k := l
	ind := 0
	for k != nil {
		if ind == pos {
			return k
		}
		k = k.Next
		ind++
	}
	return nil
}
