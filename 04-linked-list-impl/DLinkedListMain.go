package main

import "fmt"

func WhoIsPrecede(d1, d2 LData) int {
	if d1 < d2 {
		return 0
	}

	return 1
}

func main() {
	list := ListInit()
	var data LData

	list.SetSortRule(WhoIsPrecede)

	list.LInsert(11)
	list.LInsert(11)
	list.LInsert(22)
	list.LInsert(22)
	list.LInsert(33)

	// 저장된 데이터 전체 출력
	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

	if list.LFirst(&data) {
		fmt.Printf("%d ", data)

		for list.LNext(&data) {
			fmt.Printf("%d ", data)
		}
	}
	fmt.Printf("\n\n")

	// 숫자 22를 검색하여 모두 삭제
	if list.LFirst(&data) {
		if data == 22 {
			list.LRemove()
		}

		for list.LNext(&data) {
			if data == 22 {
				list.LRemove()
			}
		}
	}

	// 삭제 후 남아있는 데이터 전체 출력
	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

	if list.LFirst(&data) {
		fmt.Printf("%d ", data)

		for list.LNext(&data) {
			fmt.Printf("%d ", data)
		}
	}
	fmt.Printf("\n\n")
}
