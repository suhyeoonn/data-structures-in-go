package main

import (
	"fmt"
	"os"
)

const QUE_LEN = 100

type Queue struct {
	front  int
	rear   int
	queArr [QUE_LEN]int
}

func QueueInit() *Queue {
	// 텅 빈 경우 front와 rear은 동일위치 가리킴
	return &Queue{front: 0, rear: 0}
}

func (q *Queue) Enqueue(data int) {
	q.rear = nextPosIdx(q.rear)

	if q.rear == q.front {
		fmt.Printf("Queue Memory Error!")
		os.Exit(-1)
	}

	// fmt.Printf("R: %d\n", q.rear)
	q.queArr[q.rear] = data
}

func (q *Queue) Dequeue() int {
	if q.IsEmpty() {
		fmt.Printf("Queue Memory Error!")
		os.Exit(-1)
	}

	q.front = nextPosIdx(q.front)

	// fmt.Printf("F: %d\n", q.front)
	return q.queArr[q.front]
}

func (q *Queue) IsEmpty() bool {
	return q.front == q.rear
}

func (q *Queue) Peek() int {
	if q.IsEmpty() {
		fmt.Printf("Queue Memory Error!")
		os.Exit(-1)
	}

	return q.queArr[nextPosIdx(q.front)]
}

func nextPosIdx(pos int) int {
	if pos+1 == QUE_LEN {
		return 0
	} else {
		return pos + 1
	}
}
