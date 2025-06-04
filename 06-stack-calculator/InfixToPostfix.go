package main

import "unicode"

func ConvToRPNExp(exp []rune) {
	stack := StackInit()
	expLen := len(exp)
	var convExp []rune = make([]rune, expLen+1)

	var popOp rune
	idx := 0
	for _, tok := range exp {
		if unicode.IsDigit(tok) {
			convExp[idx] = tok
			idx++
		} else {
			switch tok {
			case '(':
				stack.Push(tok)

			case ')':
				for {
					popOp = stack.Pop()
					if popOp == '(' {
						break
					}
					convExp[idx] = popOp
					idx++
				}

			case '+', '-', '*', '/':
				for !stack.IsEmpty() && WhoPrecOp(stack.Peek(), tok) >= 0 {
					convExp[idx] = stack.Pop()
					idx++
				}
				stack.Push(tok)
			}
		}
	}

	for !stack.IsEmpty() {
		convExp[idx] = stack.Pop()
		idx++
	}

	copy(exp, convExp)
}

func GetOpPrec(op rune) int {
	switch op {
	case '*', '/':
		return 5
	case '+', '-':
		return 3
	case '(':
		return 1
	}

	return -1
}

func WhoPrecOp(op1, op2 rune) int {
	op1Prec := GetOpPrec(op1)
	op2Prec := GetOpPrec(op2)

	if op1Prec > op2Prec {
		return 1
	} else if op1Prec < op2Prec {
		return -1
	}

	return 0
}
