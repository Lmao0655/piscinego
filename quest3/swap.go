package piscine

func Swap(a, b *int) {
	A := *a
	B := *b

	*a = B
	*b = A
}
