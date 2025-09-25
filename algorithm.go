package main

import "errors"

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func luhnValid(num string) bool {
	if len(num) < 13 || !isDigits(num) {
		return false
	}
	sum, alt := 0, false
	for i := len(num) - 1; i >= 0; i-- {
		d := int(num[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
}

func computeCheckDigit(prefix string) (int, error) {
	if !isDigits(prefix) {
		return 0, errors.New("non-digit input to computeCheckDigit")
	}
	sum, alt := 0, true
	for i := len(prefix) - 1; i >= 0; i-- {
		d := int(prefix[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	if sum%10 == 0 {
		return 0, nil
	}
	return 10 - (sum % 10), nil
}
