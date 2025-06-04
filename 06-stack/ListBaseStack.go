package main

import (
	"fmt"
	"os"
)

type Node struct {
	data Data
	next *Node
}

type ListStack struct {
	head *Node
}

type LStack ListStack

func LStackInit() *LStack {
	return &LStack{}
}

func (s *LStack) IsEmpty() bool {
	return s.head == nil
}

// 리스트의 머리에 새 노드를 추가
func (s *LStack) Push(data Data) {
	newNode := &Node{data: data, next: s.head}
	s.head = newNode
}

func (s *LStack) Pop() Data {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	r := s.head
	s.head = s.head.next

	return r.data
}

func (s *LStack) Peek() Data {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	return s.head.data
}
