package main

import (
	"errors"
	"fmt"
)

// Error returned when an item is not found
var ErrNotFound = errors.New("not found")

// Finder interface
type Finder interface {
	FindByID(id int) (string, error)
}

// Empty finder implementation
type emptyFinder struct{}

// FindByID always returns ErrNotFound
func (e emptyFinder) FindByID(id int) (string, error) {
	return "", ErrNotFound
}

// Show function
func show(f Finder, id int) {
	result, err := f.FindByID(id)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Result:", result)
}

func main() {
	finder := emptyFinder{}

	show(finder, 1)
}
