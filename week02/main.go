package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

func main() {
	c := catalog.New()

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan and Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("All books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(err)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)

	// b1
	type Member struct {
		ID    int
		Name  string
		Email string
	}

	m1 := Member{
		ID:    1,
		Name:  "Alisher",
		Email: "alisher123@gmail.com",
	}

	var m2 Member

	fmt.Println("%v+", m1)
	fmt.Println("%v+", m2)

}
