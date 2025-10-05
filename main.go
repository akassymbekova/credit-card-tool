package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	if len(os.Args) < 2 {
		fmt.Println("Usage: creditcard <command> [arguments]")
		fmt.Println("Commands: validate, generate, information, issue")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "validate":
		validateCommand(os.Args[2:])
	case "generate":
		generateCommand(os.Args[2:])
	case "information":
		informationCommand(os.Args[2:])
	case "issue":
		issueCommand(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func LuhnCheck(number string) bool {
	sum := 0
	isSecond := false

	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')

		if isSecond {
			digit = digit * 2
			if digit > 9 {
				digit = digit - 9
			}
		}

		sum += digit
		isSecond = !isSecond
	}
	return sum%10 == 0
}
