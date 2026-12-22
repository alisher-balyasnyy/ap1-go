package main

import "fmt"

func main() {
	// Create a map with student scores
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	// List of students to check
	names := []string{"aigerim", "daniyar", "timur"}

	// Check each student
	for _, name := range names {
		score, ok := scores[name]

		if !ok {
			fmt.Printf("%s: no such student\n", name)
		} else if score == 0 {
			fmt.Printf("%s: score 0 (present)\n", name)
		} else {
			fmt.Printf("%s: score %d\n", name, score)
		}
	}
}
