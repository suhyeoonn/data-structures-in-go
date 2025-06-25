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

	fmt.Println(list.Count())

	var data int
	if list.First(&data) {
		fmt.Printf("%d ", data)

		// 오른쪽 노드로 이동하며 데이터 조회
		for list.Next(&data) {
			fmt.Printf("%d ", data)
		}

		// 왼쪽 노드로 이동하며 데이터 조회
		for list.Previous(&data) {
			fmt.Printf("%d ", data)
		}

		fmt.Printf("\n\n")
	}

	list.Insert(9)

	if list.First(&data) {
		fmt.Printf("%d ", data)

		// 오른쪽 노드로 이동하며 데이터 조회
		for list.Next(&data) {
			fmt.Printf("%d ", data)
		}
	}
}
