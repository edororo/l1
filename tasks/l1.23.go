package main

import "fmt"

func removeIndex(slice []int, i int) []int {
	copy(slice[i:], slice[i+1:])
	slice[len(slice)-1] = 0
	slice = slice[:len(slice)-1]
	return slice
}

func main() {
	s := []int{10, 20, 30, 40, 50}

	i := 2
	s = removeIndex(s, i)

	fmt.Println(s)
}
