package main

import "fmt"

func PostCalculatorMain() {
	postExp1 := []rune("42*8+")
	postExp2 := []rune("123+*4/")

	fmt.Printf("%s = %d \n", string(postExp1), EvalRPNExp(postExp1))
	fmt.Printf("%s = %d \n", string(postExp2), EvalRPNExp(postExp2))
}
