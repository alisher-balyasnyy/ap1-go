package main

import (
	"fmt"
)

func main() {
	// goroutine
	go fmt.Println("Hello from goroutine")
	fmt.Println("Main ends")

	// 	var wg sync.WaitGroup

	// 	for i := 0; i < 3; i++ {
	// 		wg.Add(1)

	// 		go func() {
	// 			defer wg.Done()
	// 			fmt.Println(i)
	// 		}()
	// 	}

	// 	wg.Wait()

	// 	fmt.Println("Finished")

	//
	// ch := make(chan int) // an unbuffered channel of int
	// ch <- 1
	// fmt.Println(<-ch)

	// 	ch := make(chan int, 2)

	// 	ch <- 15
	// 	ch <- 5

	// 	close(ch)

	// 	for value := range ch {
	// 		fmt.Println(value)
	// 	}
	// }
}
