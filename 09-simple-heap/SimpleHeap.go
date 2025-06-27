package main

type HeapElem struct {
	priority int
	data     rune
}

type Heap struct {
	numOfData int
	heapArr   [100]HeapElem
}

func HeapInit() *Heap {
	return &Heap{}
}

func (h *Heap) IsEmpty() bool {
	return h.numOfData == 0
}

func (h *Heap) Insert(data rune, pr int) {
	idx := h.numOfData + 1
	newNode := &HeapElem{data: data, priority: pr}

	for idx != 1 {
		if pr < h.heapArr[GetParentIdx(idx)].priority {

			h.heapArr[idx] = h.heapArr[GetParentIdx(idx)] // 교환없이 대입?
			idx = GetParentIdx(idx)
		} else {
			break
		}
	}

	h.heapArr[idx] = *newNode
	h.numOfData++
}

func (h *Heap) Delete() rune {
	retData := h.heapArr[1].data
	lastElem := h.heapArr[h.numOfData]

	parentIdx := 1
	childIdx := h.GetHiPriChildIdx(parentIdx)
	for childIdx > 0 {
		if lastElem.priority <= h.heapArr[childIdx].priority {
			break
		}

		h.heapArr[parentIdx] = h.heapArr[childIdx]
		parentIdx = childIdx
		childIdx = h.GetHiPriChildIdx(parentIdx)
	}

	h.heapArr[parentIdx] = lastElem
	h.numOfData -= 1
	return retData
}

func GetParentIdx(idx int) int {
	return idx / 2
}

func GetLeftChildIdx(idx int) int {
	return idx * 2
}

func GetRightChildIdx(idx int) int {
	return idx*2 + 1
}

func (h *Heap) GetHiPriChildIdx(idx int) int {
	// 힙에 저장된 노드의 개수와 마지막 노드의 고유번호는 일치한다.
	// 개수를 벗어났다는 건 자식 노드가 없는 단말 노드를 의미한다.
	if GetLeftChildIdx(idx) > h.numOfData {
		return 0
	} else if GetLeftChildIdx(idx) == h.numOfData {
		return GetLeftChildIdx(idx)
	} else {
		if h.heapArr[GetLeftChildIdx(idx)].priority > h.heapArr[GetRightChildIdx(idx)].priority {
			return GetRightChildIdx(idx)
		} else {
			return GetLeftChildIdx(idx)
		}
	}
}
