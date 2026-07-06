// Package utils provides common utilities for credit card operations.
package utils

// LuhnCheck validates a card number using the Luhn algorithm.
func LuhnCheck(number string) bool {
	sum := 0
	isSecond := false

	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')

		if isSecond {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		isSecond = !isSecond
	}
	return sum%10 == 0
}
