package main

import (
	"fmt"
)

func main() {
	input := []int{1, 2, 3, 4, 5}
	ch1 := make(chan int)
	ch2 := make(chan int)

	// Stage 1: doubles the value
	go func() {
		for _, v := range input {
			ch1 <- v * 2
		}
		close(ch1)
	}()

	// Stage 2: squares the value
	go func() {
		for v := range ch1 {
			ch2 <- v * v
		}
		close(ch2)
	}()

	// Print results
	for result := range ch2 {
		fmt.Println(result)
	}
}
