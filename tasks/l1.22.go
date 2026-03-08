package main

import (
	"fmt"
	"math/big"
)

func main() {

	a := new(big.Int)
	b := new(big.Int)

	a.SetString("100000000000000000000", 10)
	b.SetString("200000000000000000000", 10)

	sum := new(big.Int)
	sub := new(big.Int)
	mul := new(big.Int)
	div := new(big.Int)

	sum.Add(a, b)
	sub.Sub(a, b)
	mul.Mul(a, b)
	div.Div(a, b)

	fmt.Println("a =", a)
	fmt.Println("b =", b)

	fmt.Println("a + b =", sum)
	fmt.Println("a - b =", sub)
	fmt.Println("a * b =", mul)
	fmt.Println("a / b =", div)
}
