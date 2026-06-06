package main

import (
	"fmt"
)

func worker(ch chan string) {
	ch <- "Task Done"
}
func main() {
	ch := make(chan string)
	go worker(ch)
	result := <-ch
	fmt.Println(result)
}
