package piscine

func UltimateDivMod(a, b *int) {
	A := *a
	B := *b

	*a = A / B
	*b = A % B
}
