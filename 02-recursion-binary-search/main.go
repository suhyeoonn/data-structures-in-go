package main

import "fmt"

func main() {
	arr := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	index := BSearchRecur(arr, 0, len(arr)-1, 10)
	fmt.Println("found index: ", index)
}
func BSearchRecur(arr []int, first, last, target int) int {
	mid := (last + first) / 2
	if arr[mid] == target {
		return mid
	}

	fmt.Printf("mid: %d, first: %d, last: %d", mid, first, last)
	fmt.Println()
	if first > last {
		return -1
	}

	if target < arr[mid] {
		return BSearchRecur(arr, first, mid-1, target)
	} else {
		return BSearchRecur(arr, mid+1, last, target)
	}

}
