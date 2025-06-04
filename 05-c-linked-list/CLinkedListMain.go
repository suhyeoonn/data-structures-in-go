package main

import "fmt"

func main() {
	list := ListInit()
	var data Data

	list.LInsert(3)
	list.LInsert(4)
	list.LInsert(5)
	list.LInsertFront(2)
	list.LInsertFront(1)

	// 저장된 데이터 연속 3회 출력
	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

	if list.LFirst(&data) {
		fmt.Printf("%d ", data)

		for i := 0; i < list.LCount()*3-1; i++ {
			if list.LNext(&data) {
				fmt.Printf("%d ", data)
			}
		}
	}
	fmt.Printf("\n\n")

	// 2의 배수를 찾아서 모두 삭제
	nodeNum := list.LCount()

	if nodeNum != 0 {

		if list.LFirst(&data) {
			if data%2 == 0 {
				list.LRemove()
			}

			for i := 0; i < nodeNum; i++ {
				list.LNext(&data)
				if data%2 == 0 {
					list.LRemove()
				}
			}

		}
	}

	// 삭제 후 남아있는 데이터 전체 출력
	fmt.Printf("현재 데이터의 수: %d \n", list.LCount())

	if list.LFirst(&data) {
		fmt.Printf("%d ", data)

		for i := 0; i < list.LCount()-1; i++ {
			if list.LNext(&data) {
				fmt.Printf("%d ", data)
			}
		}

	}
	fmt.Printf("\n\n")
}
