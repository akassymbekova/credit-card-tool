package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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
	if len(args) > 0 && args[0] == "--stdin" {
		validateFromStdin()
		return
	}

	if len(args) == 0 {
		fmt.Println(os.Stderr, "Error: No numbers provided")
		os.Exit(1)
	}
	validateNumbers(args)
}

func validateFromStdin() {
	scanner := bufio.NewScanner(os.Stdin)
	var numbers []string

	for scanner.Scan() {
		line := scanner.Text()

		lineNumbers := strings.Fields(line)
		numbers = append(numbers, lineNumbers...)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading from stdin: %v\n", err)
		os.Exit(1)
	}

	if len(numbers) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No numbers provided")
		os.Exit(1)
	}

	validateNumbers(numbers)
}

func validateNumbers(numbers []string) {
	allValid := true

	for _, number := range numbers {
		number = strings.TrimSpace(number) // it will remove any extra spaces or newlines
		if number == "" {
			continue
		}

		if len(number) < 13 {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
		}

		allDigits := true
		for _, ch := range number {
			if ch < '0' || ch > '9' {
				fmt.Fprintf(os.Stderr, "INCORRECT\n")
				allDigits = false
				break
			}
		}

		if !allDigits {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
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
