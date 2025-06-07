package main

import (
	"fmt"
	"os"
)

type Node struct {
	data int
	next *Node
}

type Queue struct {
	front *Node
	rear  *Node
}

func QueueInit() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(data int) {
	newNode := &Node{data: data, next: nil}
	if q.IsEmpty() {
		q.front = newNode
		q.rear = newNode
		return
	}

	q.rear.next = newNode // 마지막 노드가 새 노드를 가리키게 하고,
	q.rear = newNode      // R이 새 노드를 가리키게 한다.
}

func (q *Queue) Dequeue() int {
	if q.IsEmpty() {
		fmt.Printf("Queue Memory Error!")
		os.Exit(-1)
	}

	d := q.front.data

	q.front = q.front.next
	return d
}

func (q *Queue) IsEmpty() bool {
	return q.front == nil
}

func (q *Queue) Peek() int {
	if q.IsEmpty() {
		fmt.Printf("Queue Memory Error!")
		os.Exit(-1)
	}

	return q.front.data
}
