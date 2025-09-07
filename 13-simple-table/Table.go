package main

const MAX_TBL = 100

type HashFunc = func(k Key) int
type Table struct {
	tbl [MAX_TBL]Slot
	hf  HashFunc
}

func TBLInit(pt *Table, f HashFunc) {
	i := 0
	for i = 0; i < MAX_TBL; i++ {
		pt.tbl[i].status = EMPTY
	}

	pt.hf = f // 해쉬 함수 등록
}

func TBLInsert(pt *Table, k Key, v Value) {
	hv := pt.hf(k)
	pt.tbl[hv].val = v
	pt.tbl[hv].key = k
	pt.tbl[hv].status = INUSE
}

func TBLDelete(pt *Table, k Key) Value {
	hv := pt.hf(k)

	if pt.tbl[hv].status != INUSE {
		return nil
	} else {
		pt.tbl[hv].status = DELETED
		return pt.tbl[hv].val
	}
}

func TBLSearch(pt *Table, k Key) Value {
	hv := pt.hf(k)

	if pt.tbl[hv].status != INUSE {
		return nil
	} else {
		return pt.tbl[hv].val
	}
}
