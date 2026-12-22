package main

import "fmt"

func main() {
	nums := []int{1, 2, 3, 4}

	// Create a slice with the first two elements
	a := nums[:2]

	// Append a new element
	a = append(a, 99)

	fmt.Println("nums:", nums)
	fmt.Println("a:", a)
}
