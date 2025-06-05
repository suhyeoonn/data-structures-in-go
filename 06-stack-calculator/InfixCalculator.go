package main

import "fmt"

func EvalInfixExp(exp []rune) int {
	expcpy := make([]rune, len(exp))
	copy(expcpy, exp)

	ConvToRPNExp(expcpy)
	return EvalRPNExp(expcpy)
}

func main() {
	exp1 := "1+2*3"
	exp2 := "(1+2)*3"
	exp3 := "((1-2)+3)*(5-2)"

	fmt.Printf("%s = %d \n", string(exp1), EvalInfixExp([]rune(exp1)))
	fmt.Printf("%s = %d \n", string(exp2), EvalInfixExp([]rune(exp2)))
	fmt.Printf("%s = %d \n", string(exp3), EvalInfixExp([]rune(exp3)))
}
