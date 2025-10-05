package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func validateCommand(args []string) {
	if len(args) > 0 && args[0] == "--stdin" {
		validateFromStdin()
		return
	}

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No numbers provided")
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
		number = strings.TrimSpace(number)
		if number == "" {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
		}

		if len(number) < 13 || len(number) > 16 {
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
