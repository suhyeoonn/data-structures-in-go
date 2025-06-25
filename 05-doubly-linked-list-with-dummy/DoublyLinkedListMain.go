package main

import "fmt"

func main() {
	list := ListInit()

	list.Insert(1)
	list.Insert(2)
	list.Insert(3)
	list.Insert(4)
	list.Insert(5)
	list.Insert(6)
	list.Insert(7)
	list.Insert(8)

	fmt.Printf("count: %d\n", list.Count())

	var data int
	if list.First(&data) {
		fmt.Printf("%d ", data)

		for list.Next(&data) {
			fmt.Printf("%d ", data)
		}
	}

	fmt.Println()

	// 2의 배수 전부 삭제
	if list.First(&data) {

		if data%2 == 0 {
			list.Remove()
		}

		for list.Next(&data) {
			if data%2 == 0 {
				list.Remove()
			}
		}
	}

	// 저장된 데이터 재조회
	if list.First(&data) {
		fmt.Printf("%d ", data)

		for list.Next(&data) {
			fmt.Printf("%d ", data)
		}
	}
}
