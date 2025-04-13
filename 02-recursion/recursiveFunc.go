package main

import "fmt"

func Recursive(num int) {
	if (num <= 0) {
		return;
	}
	fmt.Printf("Recursive call %d \n", num)
	Recursive(num-1)
	
}
