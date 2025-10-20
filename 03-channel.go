package main

import (
	"fmt"
	"time"
)

func main() {
	c := make(chan string)
	go count2("sheep", c)

	for msg := range c {
		fmt.Println(msg)
	}

	fmt.Println("Done")
}

func count2(thing string, c chan string) {
	for i := 1; i <= 5; i++ {
		c <- thing
		time.Sleep(500 * time.Millisecond)
	}

	close(c)
}
