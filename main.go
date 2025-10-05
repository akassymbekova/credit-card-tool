package main

import (
	"fmt"
	"os"
)

func main() {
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
		fmt.Println("Generate")
	case "information":
		fmt.Println("Information")
	case "issue":
		fmt.Println("Issue")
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

func validateCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No numbers provided")
		os.Exit(1)
	}

	allValid := true

	for _, number := range args {
		if len(number) < 13 {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
		}

		for _, ch := range number {
			if ch < '0' || ch > '9' {
				fmt.Fprintf(os.Stderr, "INCORRECT\n")
				allValid = false
				continue
			}
		}

		if LuhnCheck(number) {
			fmt.Println("OK")
		} else {
			fmt.Fprintln(os.Stderr, "INCORRECT")
			allValid = false
		}
	}

	if !allValid {
		os.Exit(1)
	}
}
