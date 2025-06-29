package main

import "fmt"

func comp(d1, d2 rune) int {
	return int(d2 - d1)
}

func main() {
	heap := HeapInit(comp)

	heap.Insert('A')
	heap.Insert('B')
	heap.Insert('C')
	fmt.Printf("%c \n", heap.Delete())

	heap.Insert('A')
	heap.Insert('B')
	heap.Insert('C')
	fmt.Printf("%c \n", heap.Delete())

	for !heap.IsEmpty() {
		fmt.Printf("%c \n", heap.Delete())
	}
}
