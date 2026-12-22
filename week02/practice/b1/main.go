package main

import "fmt"

type Member struct {
	ID          int
	Name, Email string
}

func main() {
	//1
	// 1. Create a member with field names
	member1 := Member{
		ID:    1,
		Name:  "Alisher",
		Email: "alisher@gmail.com",
	}

	// 2. Create a zero-value member
	var member2 Member

	// 3. Fill fields one by one
	member2.ID = 2
	member2.Name = "Arsen"
	member2.Email = "arsen@gmail.com"

	// 4. Print both members
	fmt.Printf("Member 1: %+v\n", member1)
	fmt.Printf("Member 2: %+v\n", member2)
}
