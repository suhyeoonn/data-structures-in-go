package main

import (
	"fmt"
	"os"
)

const STACK_LEN = 100

type Data int

type ArrayStack struct {
	stackArr [STACK_LEN]Data
	topIndex int
}

type Stack ArrayStack

func StackInit() *Stack {
	return &Stack{topIndex: -1}
}

func (s *Stack) IsEmpty() bool {
	return s.topIndex < 0
}

func (s *Stack) Push(data Data) {
	s.topIndex++
	s.stackArr[s.topIndex] = data
}

func (s *Stack) Pop() Data {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	rIdx := s.topIndex
	s.topIndex--
	return s.stackArr[rIdx]
}

func (s *Stack) Peek() Data {
	if s.IsEmpty() {
		fmt.Printf("Stack Memory Error!")
		os.Exit(-1)
	}

	return s.stackArr[s.topIndex]
}
