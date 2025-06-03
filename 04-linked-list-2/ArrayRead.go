package main

import "fmt"

// 배열의 단점: 배열은 메모리의 특성이 정적이어서 메모리의 길이를 변경하는 것이 불가능
func ArrayRead() {
	var arr [10]int
	readCount := 0
	var readData int
	var i int

	for {
		fmt.Printf("자연수 입력: ")
		fmt.Scanf("%d", &readData)
		if readData < 1 {
			break
		}
		readCount++
		arr[readCount] = readData
	}

	for i = 0; i < readCount; i++ {
		fmt.Printf("%d ", arr[i])
	}
}
