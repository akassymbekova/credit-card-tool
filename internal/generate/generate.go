package generate

import (
	"creditcard/internal/utils"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func GenerateCommand(args []string) {
	if len(args) == 0 {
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

	if !isValidPattern(pattern) {
		os.Exit(1)
	}

	validNumbers := generateValidNumbers(pattern)

	if len(validNumbers) == 0 {
		os.Exit(1)
	}

	if pickMode {
		rand.Seed(time.Now().UnixNano())
		randomIndex := rand.Intn(len(validNumbers))
		fmt.Println(validNumbers[randomIndex])
	} else {
		for _, number := range validNumbers {
			fmt.Println(number)
		}
	}
}

func isValidPattern(pattern string) bool {
	asteriskCount := 0
	firstAsteriskIndex := -1

	for i, ch := range pattern {
		if ch == '*' {
			asteriskCount++
			if firstAsteriskIndex == -1 {
				firstAsteriskIndex = i
			}
		} else if ch < '0' || ch > '9' {
			return false
		}
	}

	if asteriskCount < 1 || asteriskCount > 4 {
		return false
	}

	if firstAsteriskIndex+asteriskCount != len(pattern) {
		return false
	}

	if len(pattern) < 13 {
		return false
	}

	return true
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
