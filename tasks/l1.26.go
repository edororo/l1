package main

import (
	"strings"
)

func Unical(word string) bool {
	word = strings.ToLower(word)
	m := make(map[rune]struct{})
	for _, v := range word {
		if _, ok := m[v]; ok {
			return false
		}
		m[v] = struct{}{}
	}
	return true
}
