package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printError(err error) {
	msg := "ERROR: " + err.Error() + "\n"
	for _, r := range msg {
		z01.PrintRune(r)
	}
}

func PrintFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		printError(err)
		os.Exit(1)
	}
	defer file.Close()

	_, err = io.Copy(os.Stdout, file)
	if err != nil {
		printError(err)
		os.Exit(1)
	}
}

func printStdin() {
	_, err := io.Copy(os.Stdout, os.Stdin)
	if err != nil {
		printError(err)
		os.Exit(1)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printStdin()
	} else {
		for _, path := range args {
			PrintFile(path)
		}
	}
}
