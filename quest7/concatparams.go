package piscine

func ConcatParams(args []string) string {
	if len(args) <= 0 {
		return ""
	}
	str := args[0]
	for i := 1; i < len(args); i++ {
		str = str + "\n" + args[i]
	}
	return str
}
