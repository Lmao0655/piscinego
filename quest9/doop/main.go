package main

import (
	"os"
)

func ConvertToStr(n int64) string {
	if n == 0 {
		return "0"
	}

	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}

	out := ""
	for n > 0 {
		out = string('0'+(n%10)) + out
		n /= 10
	}
	return sign + out
}

func ConvertToInt(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	sign := int64(1)
	i := 0
	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}

	var result int64
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		digit := int64(s[i] - '0')
		if result > (9223372036854775807-digit)/10 {
			return 0, false
		}
		result = result*10 + digit
	}
	return result * sign, true
}

func main() {
	if len(os.Args) != 4 {
		return
	}

	a, ok1 := ConvertToInt(os.Args[1])
	b, ok2 := ConvertToInt(os.Args[3])
	if !ok1 || !ok2 {
		return
	}

	op := os.Args[2]
	switch op {
	case "+":
		if (b > 0 && a > 9223372036854775807-b) ||
			(b < 0 && a < -9223372036854775808-b) {
			return
		}
		os.Stdout.WriteString(ConvertToStr(a+b) + "\n")
	case "-":
		if (b < 0 && a > 9223372036854775807+b) ||
			(b > 0 && a < -9223372036854775808+b) {
			return
		}
		os.Stdout.WriteString(ConvertToStr(a-b) + "\n")
	case "*":
		if a != 0 && (a == -1 && b == -9223372036854775808 ||
			b == -1 && a == -9223372036854775808 ||
			a > 9223372036854775807/b ||
			a < -9223372036854775808/b) {
			return
		}
		os.Stdout.WriteString(ConvertToStr(a*b) + "\n")
	case "/":
		if b == 0 {
			os.Stdout.WriteString("No division by 0\n")
			return
		}
		os.Stdout.WriteString(ConvertToStr(a/b) + "\n")
	case "%":
		if b == 0 {
			os.Stdout.WriteString("No modulo by 0\n")
			return
		}
		os.Stdout.WriteString(ConvertToStr(a%b) + "\n")
	default:
		return
	}
}
