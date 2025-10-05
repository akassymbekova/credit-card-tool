package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func issueCommand(args []string) {
	if len(args) == 0 {
		os.Exit(1)
	}

	brandsFile := ""
	issuersFile := ""
	brandName := ""
	issuerName := ""

	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--brands=") {
			brandsFile = strings.TrimPrefix(args[i], "--brands=")
		} else if strings.HasPrefix(args[i], "--issuers=") {
			issuersFile = strings.TrimPrefix(args[i], "--issuers=")
		} else if strings.HasPrefix(args[i], "--brand=") {
			brandName = strings.TrimPrefix(args[i], "--brand=")
		} else if strings.HasPrefix(args[i], "--issuer=") {
			issuerName = strings.TrimPrefix(args[i], "--issuer=")
		}
	}

	if brandsFile == "" || issuersFile == "" || brandName == "" || issuerName == "" {
		os.Exit(1)
	}

	brands := loadBrands(brandsFile)
	issuers := loadIssuers(issuersFile)

	brandPrefix := findBrandPrefix(brandName, brands)
	issuerPrefix := findIssuerPrefix(issuerName, issuers)

	if brandPrefix == "" || issuerPrefix == "" {
		os.Exit(1)
	}

	cardNumber := generateValidCardNumber(brandPrefix, issuerPrefix)
	if cardNumber == "" {
		os.Exit(1)
	}

	fmt.Println(cardNumber)
}

func findBrandPrefix(brandName string, brands []Brand) string {
	for _, brand := range brands {
		if brand.Name == brandName {
			return brand.Prefix
		}
	}
	return ""
}

func findIssuerPrefix(issuerName string, issuers []Issuer) string {
	for _, issuer := range issuers {
		if issuer.Name == issuerName {
			return issuer.Prefix
		}
	}
	return ""
}

func generateValidCardNumber(brandPrefix, issuerPrefix string) string {
	for attempt := 0; attempt < 1000; attempt++ {
		fullPrefix := issuerPrefix

		if !strings.HasPrefix(issuerPrefix, brandPrefix) {
			fullPrefix = brandPrefix + issuerPrefix
		}

		if len(fullPrefix) > 15 {
			fullPrefix = fullPrefix[:15]
		}

		randomLength := 16 - len(fullPrefix) - 1
		if randomLength < 0 {
			continue
		}

		randomDigits := generateRandomDigits(randomLength)
		numberWithoutCheck := fullPrefix + randomDigits
		checkDigit := calculateLuhnCheckDigit(numberWithoutCheck)
		fullNumber := numberWithoutCheck + checkDigit

		if LuhnCheck(fullNumber) {
			return fullNumber
		}
	}

	return ""
}

func removeOverlap(prefix string) string {
	if len(prefix) < 2 {
		return prefix
	}

	result := string(prefix[0])
	for i := 1; i < len(prefix); i++ {
		if prefix[i] != prefix[i-1] {
			result += string(prefix[i])
		}
	}
	return result
}

func generateRandomDigits(length int) string {
	if length <= 0 {
		return ""
	}

	digits := make([]byte, length)
	for i := 0; i < length; i++ {
		digits[i] = byte(rand.Intn(10)) + '0'
	}
	return string(digits)
}

func calculateLuhnCheckDigit(number string) string {
	tempNumber := number + "0"
	sum := 0
	isSecond := false

	for i := len(tempNumber) - 1; i >= 0; i-- {
		digit := int(tempNumber[i] - '0')

		if isSecond {
			digit = digit * 2
			if digit > 9 {
				digit = digit - 9
			}
		}

		sum += digit
		isSecond = !isSecond
	}

	checkDigit := (10 - (sum % 10)) % 10
	return strconv.Itoa(checkDigit)
}
