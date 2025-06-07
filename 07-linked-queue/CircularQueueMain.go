package main

import "fmt"

func main() {
	q := QueueInit()

	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)
	q.Enqueue(4)
	q.Enqueue(5)

	for !q.IsEmpty() {
		fmt.Printf("%d \n", q.Dequeue())
	}

}
