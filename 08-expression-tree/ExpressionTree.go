package main

import (
	"fmt"
	"unicode"
)

func main() {
	tree := MakeExpTree("12+7*")

	fmt.Printf("전위 표기법의 수식: ")
	ShowPrefixTypeExp(tree)
	fmt.Println()

	fmt.Printf("중위 표기법의 수식: ")
	ShowInfixTypeExp(tree)
	fmt.Println()

	fmt.Printf("후위 표기법의 수식: ")
	ShowPostfixTypeExp(tree)
	fmt.Println()

	fmt.Printf("연산 결과: %d", EvaluateExpTree(tree))
}

func MakeExpTree(exp string) *BTreeNode {
	stack := StackInit()

	for _, s := range exp {
		if unicode.IsDigit(s) {
			stack.Push(MakeBTreeNode(int(s - '0')))
		} else {
			node := MakeBTreeNode(int(s))
			node.MakeRightSubTree(stack.Pop())
			node.MakeLeftSubTree(stack.Pop())
			stack.Push(node)
		}

	}

	return stack.Pop()
}

func ShowNodeData(data int) {
	if 0 <= data && data <= 9 {
		fmt.Printf("%d ", data)
	} else {
		fmt.Printf("%c ", data)
	}
}

func ShowPrefixTypeExp(bt *BTreeNode) {
	PreorderTraverse(bt, ShowNodeData)
}

func ShowInfixTypeExp(bt *BTreeNode) {
	if bt == nil {
		return
	}

	if bt.left != nil {
		fmt.Printf("(")
	}
	ShowInfixTypeExp(bt.left)
	ShowNodeData(bt.data)
	ShowInfixTypeExp(bt.right)

	if bt.left != nil {
		fmt.Printf(")")
	}
}

func ShowPostfixTypeExp(bt *BTreeNode) {
	PostorderTraverse(bt, ShowNodeData)
}

func EvaluateExpTree(bt *BTreeNode) int {

	if bt.left == nil {
		return bt.data
	}

	left := EvaluateExpTree(bt.left)
	right := EvaluateExpTree(bt.right)

	switch bt.data {
	case '+':
		return left + right
	case '-':
		return left - right
	case '*':
		return left * right
	case '/':
		return left / right

	}

	return 0
}
