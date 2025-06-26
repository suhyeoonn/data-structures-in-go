package main

type Node struct {
	data *BTreeNode
	next *Node
}

type Stack struct {
	head *Node
}

func StackInit() *Stack {
	return &Stack{
		head: &Node{},
	}
}

func (s *Stack) Push(data *BTreeNode) {
	newNode := &Node{
		data: data,
		next: s.head,
	}

	s.head = newNode
}

func (s *Stack) Pop() *BTreeNode {
	deleteNode := s.head
	s.head = s.head.next

	return deleteNode.data
}
