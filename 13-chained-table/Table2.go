package main

import "fmt"

const MAX_TBL = 100

type HashFunc = func(k Key) int
type Table struct {
	tbl [MAX_TBL]*List
	hf  HashFunc
}

func TBLInit(pt *Table, f HashFunc) {
	for i := 0; i < MAX_TBL; i++ {
		pt.tbl[i] = ListInit()
	}
	pt.hf = f // 해쉬 함수 등록
}

func TBLInsert(pt *Table, k Key, v Value) {
	hv := pt.hf(k)
	ns := Slot{key: k, val: v}
	if TBLSearch(pt, k) != nil {
		fmt.Println("키 중복 오류 발생")
		return
	} else {
		pt.tbl[hv].LInsert(LData(ns))
	}
}

func TBLDelete(pt *Table, k Key) Value {
	hv := pt.hf(k)

	var cSlot LData
	if pt.tbl[hv].LFirst(&cSlot) {
		if cSlot.key == k {
			pt.tbl[hv].LRemove()
			return cSlot.val
		} else {
			for pt.tbl[hv].LNext(&cSlot) {
				if cSlot.key == k {
					pt.tbl[hv].LRemove()
					return cSlot.val
				}
			}
		}
	}

	return nil
}

func TBLSearch(pt *Table, k Key) Value {
	hv := pt.hf(k)
	var cSlot LData

	if pt.tbl[hv].LFirst(&cSlot) {
		if cSlot.key == k {
			return cSlot.val
		} else {
			for pt.tbl[hv].LNext(&cSlot) {
				if cSlot.key == k {
					return cSlot.val
				}
			}
		}

	}
	return nil

}
