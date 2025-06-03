package main

import "fmt"

func main()  {
	// Recursive(3)	
	// result := RecursiveFactorial(4)
	for i := 1; i < 15; i++ {
		result := Fibo(i)
		fmt.Printf(" %d", result)
	}
	
}