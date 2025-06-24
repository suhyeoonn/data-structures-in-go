package main

type Node struct {
	data int
	next *Node
	prev *Node
}

type DoublyLinkedList struct {
	head  *Node
	cur   *Node
	count int
}

func ListInit() *DoublyLinkedList {
	return &DoublyLinkedList{}
}

func (l *DoublyLinkedList) Insert(value int) {
	newNode := &Node{
		data: value,
		next: l.head,
	}

	if l.head != nil {
		l.head.prev = newNode
	}

	l.head = newNode

	l.count++
}

func (l *DoublyLinkedList) Count() int {
	return l.count
}

func (l *DoublyLinkedList) First(data *int) bool {
	if l.head == nil {
		return false
	}

	l.cur = l.head
	*data = l.cur.data

	return true

}

func (l *DoublyLinkedList) Next(data *int) bool {
	if l.cur.next == nil {
		return false
	}

	l.cur = l.cur.next

	*data = l.cur.data

	return true
}

func (l *DoublyLinkedList) Previous(data *int) bool {
	if l.cur.prev == nil {
		return false
	}

	l.cur = l.cur.prev

	*data = l.cur.data

	return true
}
