// Package validate implements the validate command.
package validate

import (
	"bufio"
	"creditcard/internal/utils"
	"fmt"
	"os"
	"strings"
)

// ValidateCommand processes the validate command.
func ValidateCommand(args []string) {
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

// hasValidBrandPrefix checks if the number starts with a known brand prefix.
func hasValidBrandPrefix(number string) bool {
	if len(number) < 2 {
		return false
	}

	switch {
	case strings.HasPrefix(number, "4"):
		return len(number) == 13 || len(number) == 16
	case len(number) == 16 && strings.HasPrefix(number, "5"):
		// MasterCard: 51-55
		second := number[1]
		return second >= '1' && second <= '5'
	case len(number) == 15 && (strings.HasPrefix(number, "34") || strings.HasPrefix(number, "37")):
		return true
	default:
		return false
	}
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

		number = strings.ReplaceAll(number, " ", "")

		if len(number) < 13 || len(number) > 16 {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
		}

		if isAllZeros(number) {
			fmt.Fprintf(os.Stderr, "INCORRECT\n")
			allValid = false
			continue
		}

		if !hasValidBrandPrefix(number) {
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

		if utils.LuhnCheck(number) {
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

func isAllZeros(s string) bool {
	for _, ch := range s {
		if ch != '0' {
			return false
		}
	}
	return true
}
