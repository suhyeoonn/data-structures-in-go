package main

import "fmt"

func main() {
	heap := HeapInit()

	heap.Insert('A', 1)
	heap.Insert('B', 2)
	heap.Insert('C', 3)
	fmt.Printf("%c \n", heap.Delete())

	heap.Insert('A', 1)
	heap.Insert('B', 2)
	heap.Insert('C', 3)
	fmt.Printf("%c \n", heap.Delete())

	for !heap.IsEmpty() {
		fmt.Printf("%c \n", heap.Delete())
	}
}
