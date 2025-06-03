package main

import "fmt"

const LIST_LEN = 100

type LData *NameCard

type ArrayList struct {
	arr         [LIST_LEN]LData
	numOfData   int // 저장된 데이터의 수
	curPosition int // 데이터 참조위치를 기록 (배열의 인덱스값 저장)
}

type List ArrayList

func ListInit() *List {
	l := List{}
	l.numOfData = 0    // 리스트에 저장된 데이터 수는 0
	l.curPosition = -1 // 현재 아무 위치도 가리키지 않음
	return &l          //포인터 전달
}

func (l *List) LInsert(data LData) {
	if l.numOfData >= LIST_LEN { // 저장 공간 없음
		fmt.Println("저장이 불가능합니다.")
		return
	}

	l.arr[l.numOfData] = data
	l.numOfData++
}

// curPosition에 저장된 값을 0으로 재설정함으로써 데이터의 참조가 앞에서부터 다시 진행되도록 하는 역할을 한다.
func (l *List) LFirst(pdata *LData) bool {
	if l.numOfData == 0 {
		return false
	}

	l.curPosition = 0 // 참조 위치 초기화. 첫번째 데이터의 참조를 의미
	*pdata = l.arr[0]
	return true
}

func (l *List) LNext(pdata *LData) bool {
	if l.curPosition >= l.numOfData-1 {
		return false
	}

	l.curPosition++
	*pdata = l.arr[l.curPosition]
	return true
}

func (l *List) LCount() int {
	return l.numOfData
}

// 앞에서부터 데이터를 채우는 것이 원칙이니 중간에 데이터가 삭제되면, 뒤에 저장된 데이터들을 한칸씩 앞으로 이동시켜서 그 빈 공간을 메워야 한다.
func (l *List) LRemove() LData {
	rpos := l.curPosition // 삭제할 데이터의 인덱스 값 참조
	num := l.numOfData
	rdata := l.arr[rpos] // 삭제할 데이터를 임시로 저장

	// 삭제를 위한 데이터의 이동을 진행하는 반복문
	for i := rpos; i < num-1; i++ {
		l.arr[i] = l.arr[i+1]
	}

	l.numOfData--
	l.curPosition-- // 참조위치를 하나 앞으로 옮긴다. 그렇지 않으면 아직 참조가 이뤄지지 않은, 뒤에서 한 칸 앞으로 이동한 데이터를 가리키게 된다.
	return rdata
}
