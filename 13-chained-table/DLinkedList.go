package main

type LData Slot

type Node struct {
	data LData
	next *Node
}

type CompFunc func(d1, d2 LData) int

type LinkedList struct {
	head      *Node
	cur       *Node
	before    *Node
	numOfData int
	comp      CompFunc
}

type List LinkedList

func ListInit() *List {
	return &List{head: &Node{}, numOfData: 0}
}

func (l *List) LInsert(data LData) {
	if l.comp == nil {
		l.fInsert(data)
	} else { // 정렬기준이 마련되었다면, 정렬기준에 근거하여 노드를 추가
		l.sInsert(data)
	}
}

func (l *List) LFirst(pdata *LData) bool {
	// 첫번째 노드는 더미노드 이후의 노드를 뜻한다.
	if l.head.next == nil {
		return false
	}

	l.before = l.head
	l.cur = l.head.next

	*pdata = l.cur.data
	return true
}

func (l *List) LNext(pdata *LData) bool {
	if l.cur.next == nil {
		return false
	}

	l.before = l.cur
	l.cur = l.cur.next

	*pdata = l.cur.data
	return true
}

func (l *List) LRemove() LData {
	rdata := l.cur.data

	l.before.next = l.cur.next
	l.cur = l.before

	l.numOfData--

	return rdata
}

func (l *List) LCount() int {
	return l.numOfData
}

func (l *List) SetSortRule(comp CompFunc) {
	l.comp = comp
}

func (l *List) fInsert(data LData) {
	newNode := &Node{data: data, next: l.head.next} // 새 노드가 다른 노드를 가리키게 함
	l.head.next = newNode                           // 더미 노드가 새 노드를 가리키게 함

	l.numOfData++
}

func (l *List) sInsert(data LData) {
	newNode := &Node{data: data}
	pred := l.head // 더미 노드를 가리킴

	// 0이면 첫번째인자가 head에 더 가까움
	for pred.next != nil && l.comp(data, pred.next.data) != 0 {
		pred = pred.next // 다음 노드로 이동
	}

	newNode.next = pred.next
	pred.next = newNode

	l.numOfData++

}
