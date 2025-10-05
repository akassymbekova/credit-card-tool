package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())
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
		generateCommand(os.Args[2:])
	case "information":
		informationCommand(os.Args[2:])
	case "issue":
		issueCommand(os.Args[2:])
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

func generateCommand(args []string) {
	if len(args) == 0 {
		os.Exit(1)
	}

	pickMode := false
	pattern := args[0]

	if len(args) >= 2 && args[0] == "--pick" {
		pickMode = true
		pattern = args[1]
	}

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

		if LuhnCheck(number) {
			validNumbers = append(validNumbers, number)
		}
	}
	return validNumbers
}

func informationCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: Missing required argumants")
		os.Exit(1)
	}

	brandsFile := ""
	issuersFile := ""
	useStdin := false
	var numbers []string

	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--brands=") {
			brandsFile = strings.TrimPrefix(args[i], "--brands=")
		} else if strings.HasPrefix(args[i], "--issuers=") {
			issuersFile = strings.TrimPrefix(args[i], "--issuers=")
		} else if args[i] == "--stdin" {
			useStdin = true
		} else {
			numbers = append(numbers, args[i])
		}
	}

	if brandsFile == "" || issuersFile == "" {
		fmt.Fprintln(os.Stderr, "Error: Both --brands and --issuers are required")
		os.Exit(1)
	}

	if useStdin {
		stdinNumbers := readFromStdin()
		numbers = append(numbers, stdinNumbers...)
	}

	if len(numbers) == 0 {
		fmt.Fprintln(os.Stderr, "Error: No card numbers provided")
		os.Exit(1)
	}

	brands := loadBrands(brandsFile)
	issuers := loadIssuers(issuersFile)

	for _, number := range numbers {
		printCardInformation(number, brands, issuers)
	}
}

func readFromStdin() []string {
	scanner := bufio.NewScanner(os.Stdin)
	var numbers []string

	for scanner.Scan() {
		line := scanner.Text()
		lineNumbers := strings.Fields(line)
		numbers = append(numbers, lineNumbers...)
	}

	return numbers
}

type Brand struct {
	Name   string
	Prefix string
}

type Issuer struct {
	Name   string
	Prefix string
}

func loadBrands(filename string) []Brand {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening brands file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var brands []Brand
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}

		brands = append(brands, Brand{
			Name:   strings.TrimSpace(parts[0]),
			Prefix: strings.TrimSpace(parts[1]),
		})
	}
	return brands
}

func loadIssuers(filename string) []Issuer {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error openeing issuers file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	var issuers []Issuer
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}

		issuers = append(issuers, Issuer{
			Name:   strings.TrimSpace(parts[0]),
			Prefix: strings.TrimSpace(parts[1]),
		})
	}
	return issuers
}

func printCardInformation(number string, brands []Brand, issuers []Issuer) {
	number = strings.TrimSpace(number)

	fmt.Println(number)

	valid := LuhnCheck(number)
	if valid {
		fmt.Println("Correct: yes")
	} else {
		fmt.Println("Correct: no")
		fmt.Println("Card Brand: -")
		fmt.Println("Card Issuer: -")
		fmt.Println()
		return
	}

	brand := findBrand(number, brands)
	if brand != "" {
		fmt.Printf("Card Brand: %s\n", brand)
	} else {
		fmt.Println("Card Brand: -")
	}

	issuer := findIssuer(number, issuers)
	if issuer != "" {
		fmt.Printf("Card Issuer: %s\n", issuer)
	} else {
		fmt.Println("Card Issuer: -")
	}
}

func findBrand(number string, brands []Brand) string {
	for _, brand := range brands {
		if strings.HasPrefix(number, brand.Prefix) {
			return brand.Name
		}
	}
	return ""
}

func findIssuer(number string, issuers []Issuer) string {
	for _, issuer := range issuers {
		if strings.HasPrefix(number, issuer.Prefix) {
			return issuer.Name
		}
	}
	return ""
}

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
