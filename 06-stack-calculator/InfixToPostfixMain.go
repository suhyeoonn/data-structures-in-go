package main

import "fmt"

func InfixToPostfixMain() {
	exp1 := []rune("1+2*3")
	exp2 := []rune("(1+2)*3")
	exp3 := []rune("((1+2)*3)*(5-2)")

	ConvToRPNExp(exp1)
	ConvToRPNExp(exp2)
	ConvToRPNExp(exp3)

	fmt.Println(string(exp1))
	fmt.Println(string(exp2))
	fmt.Println(string(exp3))
}
