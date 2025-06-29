package main

type PQueue = Heap
type PData = rune

func PQueueInit(pc PriorityComp) *PQueue {
	return HeapInit(pc)
}

func (p *PQueue) PIsEmpty() bool {
	return p.IsEmpty()
}

func (p *PQueue) Enqueue(data string) {
	p.Insert(data)
}

func (p *PQueue) Dequeue() string {
	return p.Delete()
}
