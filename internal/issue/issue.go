package issue

import (
	"creditcard/internal/information"
	"creditcard/internal/utils"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func IssueCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no arguments provided")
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

	if brandsFile == "" {
		fmt.Fprintln(os.Stderr, "Error: missing --brands argument")
		os.Exit(1)
	}
	if issuersFile == "" {
		fmt.Fprintln(os.Stderr, "Error: missing --issuers argument")
		os.Exit(1)
	}
	if brandName == "" {
		fmt.Fprintln(os.Stderr, "Error: missing --brand argument")
		os.Exit(1)
	}
	if issuerName == "" {
		fmt.Fprintln(os.Stderr, "Error: missing --issuer argument")
		os.Exit(1)
	}

	brands := information.LoadBrands(brandsFile)
	issuers := information.LoadIssuers(issuersFile)

	brandPrefix := findBrandPrefix(brandName, brands)
	if brandPrefix == "" {
		fmt.Fprintln(os.Stderr, "Error: brand not found or there is issue with files")
		os.Exit(1)
	}

	issuerPrefix := findIssuerPrefix(issuerName, issuers)
	if issuerPrefix == "" {
		fmt.Fprintln(os.Stderr, "Error: issuer not found")
		os.Exit(1)
	}

	cardNumber := generateValidCardNumber(brandPrefix, issuerPrefix)
	if cardNumber == "" {
		fmt.Fprintln(os.Stderr, "Error: cannot generate valid card number")
		os.Exit(1)
	}

	fmt.Println(cardNumber)
}

func findBrandPrefix(brandName string, brands []information.Brand) string {
	for _, brand := range brands {
		if brand.Name == brandName {
			return brand.Prefix
		}
	}
	return ""
}

func findIssuerPrefix(issuerName string, issuers []information.Issuer) string {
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
			fullPrefix = issuerPrefix
		}

		if len(fullPrefix) > 15 {
			return ""
		}

		randomLength := 15 - len(fullPrefix)
		if randomLength < 0 {
			randomLength = 0
		}

		randomDigits := generateRandomDigits(randomLength)
		numberWithoutCheck := fullPrefix + randomDigits

		if len(numberWithoutCheck) < 15 {
			paddingNeeded := 15 - len(numberWithoutCheck)
			numberWithoutCheck += generateRandomDigits(paddingNeeded)
		}

		checkDigit := calculateLuhnCheckDigit(numberWithoutCheck)
		fullNumber := numberWithoutCheck + checkDigit

		if utils.LuhnCheck(fullNumber) && len(fullNumber) == 16 && strings.HasPrefix(fullNumber, brandPrefix) {
			return fullNumber
		}
	}

	return ""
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
