package main

type PriorityComp = func(d1, d2 rune) int
type Heap struct {
	comp      PriorityComp
	numOfData int
	heapArr   [100]rune
}

func HeapInit(pc PriorityComp) *Heap {
	return &Heap{
		comp: pc,
	}
}
func (h *Heap) IsEmpty() bool {
	return h.numOfData == 0
}

func (h *Heap) Insert(data rune) {
	idx := h.numOfData + 1
	for idx != 1 {
		if h.comp(data, h.heapArr[GetParentIdx(idx)]) > 0 {
			h.heapArr[idx] = h.heapArr[GetParentIdx(idx)]
			idx = GetParentIdx(idx)

		} else {
			break
		}

	}
	h.heapArr[idx] = data
	h.numOfData++
}

func (h *Heap) GetHiPriChildIdx(idx int) int {
	if GetLeftChildIDx(idx) > h.numOfData {
		return 0
	} else if GetLeftChildIDx(idx) == h.numOfData {
		return GetLeftChildIDx(idx)
	} else {
		if h.comp(h.heapArr[GetLeftChildIDx(idx)], h.heapArr[GetRightChildIDx(idx)]) < 0 {
			return GetRightChildIDx(idx)
		} else {
			return GetLeftChildIDx(idx)
		}
	}

}

func (h *Heap) Delete() rune {
	removeData := h.heapArr[1]
	lastElem := h.heapArr[h.numOfData]

	parentIdx := 1
	childIdx := h.GetHiPriChildIdx(parentIdx)

	for {
		if childIdx == 0 {
			break
		}

		if h.comp(lastElem, h.heapArr[childIdx]) >= 0 {
			break
		}

		h.heapArr[parentIdx] = h.heapArr[childIdx]
		parentIdx = childIdx
		childIdx = h.GetHiPriChildIdx(parentIdx)
	}
	h.heapArr[parentIdx] = lastElem
	h.numOfData--

	return removeData
}

func GetParentIdx(idx int) int {
	return idx / 2
}

func GetLeftChildIDx(idx int) int {
	return idx * 2
}

func GetRightChildIDx(idx int) int {
	return idx*2 + 1
}
