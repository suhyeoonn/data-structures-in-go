package main

import "fmt"

func DataPriorityComp(ch1, ch2 HData) int {
	return len(ch2) - len(ch1)
}
func main() {
	pq := PQueueInit(DataPriorityComp)

	pq.Enqueue("A")
	pq.Enqueue("Bb")
	pq.Enqueue("Ccc")
	fmt.Printf("%s \n", pq.Dequeue())

	pq.Enqueue("Aaz")
	pq.Enqueue("B")
	pq.Enqueue("C")
	fmt.Printf("%s \n", pq.Dequeue())

	for !pq.PIsEmpty() {
		fmt.Printf("%s \n", pq.Dequeue())
	}
}
