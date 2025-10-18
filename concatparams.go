package piscine

func ConcatParams(args []string) string {
	str := ""
	for i, arg := range args {
		str += arg
		if i != len(args)-1 {
			str += "\n"
		}
	}
	return str
}
