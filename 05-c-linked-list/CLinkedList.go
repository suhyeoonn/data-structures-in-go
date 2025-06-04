package main

type Data int

type Node struct {
	data Data
	next *Node
}

type CList struct {
	tail      *Node
	cur       *Node
	before    *Node
	numOfData int
}

type List CList

func ListInit() *List {
	return &List{numOfData: 0}
}

func (l *List) LInsert(data Data) {

	newNode := &Node{data: data}
	if l.tail == nil {
		l.tail = newNode
		newNode.next = newNode
	} else {
		newNode.next = l.tail.next
		l.tail.next = newNode
		l.tail = newNode // LInsertFront 함수와 유일한 차이점
	}
	l.numOfData++
}

func (l *List) LInsertFront(data Data) {
	newNode := &Node{data: data}
	if l.tail == nil {
		l.tail = newNode
		newNode.next = newNode
	} else {
		newNode.next = l.tail.next
		l.tail.next = newNode
	}
	l.numOfData++

}

func (l *List) LFirst(data *Data) bool {
	if l.tail == nil {
		return false
	}
	l.before = l.tail
	l.cur = l.tail.next
	*data = l.cur.data
	return true
}

func (l *List) LNext(data *Data) bool {
	if l.tail == nil {
		return false
	}

	l.before = l.cur
	l.cur = l.cur.next
	*data = l.cur.data
	return true
}

func (l *List) LRemove() {
	if l.cur == l.tail {
		if l.tail == l.tail.next {
			l.tail = nil
		} else {
			l.tail = l.before
		}
	}
	l.before.next = l.cur.next
	l.cur = l.before
	l.numOfData--
}

func (l *List) LCount() int {
	return l.numOfData
}
