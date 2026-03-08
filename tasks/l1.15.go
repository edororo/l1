package main

import "fmt"

var justString string

func createHugeString(size int) string {
	b := make([]byte, size)
	for i := range b {
		b[i] = 'A'
	}
	return string(b)
}

func someFunc() {
	v := createHugeString(1 << 10)
	b := make([]byte, 100)
	copy(b, v[:100])
	justString = string(b)
}

func main() {
	someFunc()
	fmt.Println(len(justString))
}
