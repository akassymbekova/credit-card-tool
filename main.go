package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: creditcard <number>")
		return
	}
	num := os.Args[1]
	if luhnValid(num) {
		fmt.Println("OK")
	} else {
		fmt.Println("INCORRECT")
	}
}
