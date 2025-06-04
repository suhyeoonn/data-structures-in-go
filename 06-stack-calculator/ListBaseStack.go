package main

import (
	"fmt"
	"os"
)

type Node struct {
	rune rune
	next *Node
}

type ListStack struct {
	head *Node
}

type Stack ListStack

func StackInit() *Stack {
	return &Stack{}
}

func (s *Stack) IsEmpty() bool {
	return s.head == nil
}

// 리스트의 머리에 새 노드를 추가
func (s *Stack) Push(rune rune) {
	newNode := &Node{rune: rune, next: s.head}
	s.head = newNode
}

func (s *Stack) Pop() rune {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	r := s.head
	s.head = s.head.next

	return r.rune
}

func (s *Stack) Peek() rune {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	return s.head.rune
}
