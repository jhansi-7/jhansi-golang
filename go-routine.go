package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello from goroutines")
}
func main() {
	go sayHello()
	time.Sleep(time.Second)
	fmt.Println("main finished")
}
