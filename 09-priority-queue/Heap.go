package main

type HData = string
type PriorityComp = func(d1, d2 string) int

type Heap struct {
	comp      PriorityComp
	numOfData int
	heapArr   [100]string
}

func HeapInit(comp PriorityComp) *Heap {
	return &Heap{
		comp: comp,
	}
}

func (h *Heap) IsEmpty() bool {
	return h.numOfData == 0
}

func (h *Heap) Insert(data string) {
	idx := h.numOfData + 1
	pIdx := GetParentIdx(idx)
	for pIdx > 0 {
		if h.comp(data, h.heapArr[pIdx]) > 0 {
			h.heapArr[idx] = h.heapArr[pIdx]
			idx = pIdx
			pIdx = GetParentIdx(idx)
		} else {
			break
		}
	}
	h.heapArr[idx] = data
	h.numOfData++
}

func (h *Heap) Delete() string {
	removed := h.heapArr[1]
	el := h.heapArr[h.numOfData]
	idx := 1
	child := h.GetHiPriChildIdx(idx)
	for child > 0 {
		if h.comp(el, h.heapArr[child]) > 0 {
			break
		}
		h.heapArr[idx] = h.heapArr[child]
		idx = child
		child = h.GetHiPriChildIdx(idx)
	}

	h.heapArr[idx] = el
	h.numOfData--

	return removed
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
	left := GetLeftChildIdx(idx)
	right := GetRightChildIdx(idx)

	if left > h.numOfData {
		return 0
	} else if left == h.numOfData {
		return left
	} else {
		if h.comp(h.heapArr[left], h.heapArr[right]) > 0 {
			return left
		} else {
			return right
		}
	}
}
