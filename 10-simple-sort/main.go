package main

import "fmt"

func main() {
	arr := []int{3, 2, 4, 1}

	// BubbleSort(arr)
	// SelectionSort(arr)
	InsertSort(arr)

	for _, v := range arr {
		fmt.Printf("%d ", v)
	}
	fmt.Println()
}

func BubbleSort(arr []int) {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				tmp := arr[j]
				arr[j] = arr[j+1]
				arr[j+1] = tmp
			}
		}
	}
}

func SelectionSort(arr []int) {
	for i := 0; i < len(arr)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[minIdx] {
				minIdx = j
			}
		}
		tmp := arr[i]
		arr[i] = arr[minIdx]
		arr[minIdx] = tmp
	}
}

func InsertSort(arr []int) {
	var i, j int
	for i = 1; i < len(arr); i++ {
		insData := arr[i]
		for j = i - 1; j >= 0; j-- {
			if arr[j] > insData {
				arr[j+1] = arr[j]

			} else {
				break
			}
		}
		arr[j+1] = insData
	}
}
