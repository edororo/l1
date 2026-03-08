package main

import (
	"fmt"
	"strings"
)

func reverseString(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func main() {
	var input string
	fmt.Scanln(&input)

	input = strings.TrimSpace(input)
	fmt.Println(reverseString(input))
}
