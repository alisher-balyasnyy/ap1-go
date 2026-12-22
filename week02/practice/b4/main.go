package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Year   int
}

func main() {
	books := []Book{
		{Title: "Go Basics", Author: "John", Year: 2022},
		{Title: "Python Guide", Author: "Alex", Year: 2021},
		{Title: "Java Programming", Author: "Mike", Year: 2022},
		{Title: "Clean Code", Author: "Robert", Year: 2020},
		{Title: "Go Advanced", Author: "David", Year: 2022},
		{Title: "Algorithms", Author: "Tom", Year: 2021},
	}

	yearCount := make(map[int]int)

	// Count books
	for _, book := range books {
		yearCount[book.Year]++
	}

	fmt.Println("Books by year:")

	for year, count := range yearCount {
		fmt.Printf("%d: %d books\n", year, count)
	}

	// Print books from 2022
	fmt.Println("Books from 2022:", yearCount[2022])
}
