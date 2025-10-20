package main

import (
	"fmt"
	"time"
)

func main() {
	go count("sheep")
	count("fish")
}

func count(thing string) {
	for i := 1; true; i++ {
		fmt.Println(thing, i)
		time.Sleep(500 * time.Millisecond)
	}
}
