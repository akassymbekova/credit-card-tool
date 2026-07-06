// Package generate implements the generate command.
package generate

import (
	"creditcard/internal/utils"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

// GenerateCommand processes the generate command.
func GenerateCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No pattern provided")
		fmt.Fprintln(os.Stderr, "Usage: generate <pattern> or generate --pick <pattern>")
		os.Exit(1)
	}

	pickMode := false
	pattern := args[0]

	if len(args) >= 2 && args[0] == "--pick" {
		pickMode = true
		pattern = args[1]
	}

	if strings.Contains(pattern, "* ") || strings.Contains(pattern, " *") {
		fmt.Fprintln(os.Stderr, "Error: Spaces between asterisks are not allowed")
		os.Exit(1)
	}

	pattern = strings.ReplaceAll(pattern, " ", "")

	if err := isValidPattern(pattern); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	validNumbers := generateValidNumbers(pattern)

	if len(validNumbers) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No valid card numbers found for this pattern")
		os.Exit(1)
	}

	if pickMode {
		// Используем локальный генератор вместо глобального rand.Seed
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		randomIndex := rng.Intn(len(validNumbers))
		fmt.Println(validNumbers[randomIndex])
	} else {
		for _, number := range validNumbers {
			fmt.Println(number)
		}
	}
}

func isValidPattern(pattern string) error {
	asteriskCount := 0
	firstAsteriskIndex := -1

	for i, ch := range pattern {
		if ch == '*' {
			asteriskCount++
			if firstAsteriskIndex == -1 {
				firstAsteriskIndex = i
			}
		} else if ch < '0' || ch > '9' {
			return fmt.Errorf("Error: Pattern contains invalid character '%c' (only digits and asterisks allowed)", ch)
		}
	}

	if asteriskCount < 1 {
		return fmt.Errorf("Error: Pattern must contain at least one asterisk (*)")
	}

	if asteriskCount > 4 {
		return fmt.Errorf("Error: Pattern cannot contain more than 4 asterisks")
	}

	if firstAsteriskIndex+asteriskCount != len(pattern) {
		return fmt.Errorf("Error: Asterisks must be at the end of the pattern")
	}

	if len(pattern) < 13 {
		return fmt.Errorf("Error: Pattern must be at least 13 characters long")
	}

	return nil
}

func generateValidNumbers(pattern string) []string {
	var validNumbers []string
	asteriskCount := strings.Count(pattern, "*")

	maxNumber := 1
	for i := 0; i < asteriskCount; i++ {
		maxNumber *= 10
	}

	for i := 0; i < maxNumber; i++ {
		replacement := fmt.Sprintf("%0*d", asteriskCount, i)

		number := pattern
		for j := 0; j < asteriskCount; j++ {
			number = strings.Replace(number, "*", string(replacement[j]), 1)
		}

		if utils.LuhnCheck(number) {
			validNumbers = append(validNumbers, number)
		}
	}
	return validNumbers
}
