package main

import "fmt"

func ArrayBaseStackMain() {
	stack := StackInit()

	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	stack.Push(4)
	stack.Push(5)

	fmt.Printf("peek: %d \n", stack.Peek())

	for !stack.IsEmpty() {
		fmt.Printf("%d ", stack.Pop())
	}
}
