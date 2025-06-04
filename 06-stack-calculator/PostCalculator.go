package main

import "unicode"

func EvalRPNExp(exp []rune) int {
	stack := StackInit()

	for _, tok := range exp {
		if unicode.IsDigit(tok) {
			stack.Push(tok - '0') // 문자를 숫자로 바꾸려면 아스키코드값에서 '0'의 코드값을 빼면 된다. 아니면 strconv 패키지 쓰던가
		} else {
			op2 := stack.Pop()
			op1 := stack.Pop()

			switch tok {
			case '+':
				stack.Push(rune(op1 + op2))
			case '-':
				stack.Push(rune(op1 - op2))
			case '*':
				stack.Push(rune(op1 * op2))
			case '/':
				stack.Push(rune(op1 / op2))
			}
		}
	}

	return int(stack.Pop())
}
