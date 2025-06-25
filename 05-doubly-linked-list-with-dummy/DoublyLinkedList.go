package main

type Node struct {
	data int
	next *Node
	prev *Node
}

type DoublyLinkedList struct {
	head      *Node
	tail      *Node
	cur       *Node
	numOfData int
}

type List = DoublyLinkedList

func ListInit() *List {
	headNode := &Node{}
	tailNode := &Node{}

	tailNode.prev = headNode
	headNode.next = tailNode

	return &DoublyLinkedList{
		head: headNode,
		tail: tailNode,
	}
}

func (l *List) Insert(data int) {
	newNode := &Node{
		data: data,
	}

	newNode.prev = l.tail.prev
	newNode.next = l.tail

	l.tail.prev.next = newNode
	l.tail.prev = newNode

	l.numOfData++
}

func (l *List) First(data *int) bool {
	if l.head.next == l.tail {
		return false
	}

	l.cur = l.head.next

	*data = l.cur.data

	return true
}

func (l *List) Next(data *int) bool {

	if l.cur.next == l.tail {
		return false
	}

	l.cur = l.cur.next

	*data = l.cur.data
	return true
}

func (l *List) Count() int {
	return l.numOfData
}

func (l *List) Remove() int {
	removeData := l.cur.data

	l.cur.prev.next = l.cur.next
	l.cur.next.prev = l.cur.prev

	l.numOfData--

	return removeData
}
