package main

import "fmt"

func main() {
	arr := []int{1, 3, 5, 7, 9}
	index := ISearch(arr, 0, len(arr)-1, 10)
	fmt.Println("found index: ", index)
}
func ISearch(arr []int, first, last, target int) int {
	mid := int(float64(target-arr[first])/float64(arr[last]-arr[first])*float64(last-first)) + first
	if arr[first] > last || arr[last] < target {
		return -1
	}

	fmt.Printf("mid: %d, first: %d, last: %d", mid, first, last)
	fmt.Println()

	if arr[mid] == target {
		return mid
	} else if target < arr[mid] {
		return ISearch(arr, first, mid-1, target)
	} else {
		return ISearch(arr, mid+1, last, target)
	}

}
