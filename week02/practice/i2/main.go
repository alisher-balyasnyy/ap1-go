package main

import "fmt"

type Book struct {
	Title  string
	Author string
	Year   int
}

// Group books by author
func byAuthor(books []Book) map[string][]Book {
	result := make(map[string][]Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}

	return result
}

func main() {
	books := []Book{
		{Title: "Go Basics", Author: "John", Year: 2022},
		{Title: "Python Guide", Author: "Alex", Year: 2021},
		{Title: "Go Advanced", Author: "John", Year: 2023},
		{Title: "Clean Code", Author: "Robert", Year: 2020},
		{Title: "Algorithms", Author: "Alex", Year: 2022},
	}

	// Group books
	grouped := byAuthor(books)

	// Print titles of one author
	author := "John"

	fmt.Println("Books by", author+":")

	for _, book := range grouped[author] {
		fmt.Println(book.Title)
	}
}
