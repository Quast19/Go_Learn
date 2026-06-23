package main

import (
	"fmt"
	"sync"
)

var wg = sync.WaitGroup{}

func main() {
	fmt.Println("Come back")
	for i := 1; i < 5; i++ {
		wg.Add(2)
		go add(i, i+1, "Shriganesh")
		go intDivision(i, i+1)
	}
	wg.Wait()
}

func add(x int, y int, s string) {
	fmt.Println(x+y, s)
	wg.Done()
}

func intDivision(numerator int, denominator int) int {
	var result int = numerator / denominator
	fmt.Println(result)
	wg.Done()
	return result

}
