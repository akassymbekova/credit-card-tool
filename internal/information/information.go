// Package information implements the information command.
package information

import (
	"bufio"
	"creditcard/internal/utils"
	"fmt"
	"os"
	"strings"
)

// Brand represents a card brand with its prefix.
type Brand struct {
	Name   string
	Prefix string
}

// Issuer represents a card issuer with its prefix.
type Issuer struct {
	Name   string
	Prefix string
}

// InformationCommand processes the information command.
func InformationCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: Missing required arguments")
		os.Exit(1)
	}

	brandsFile := ""
	issuersFile := ""
	useStdin := false
	var numbers []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case strings.HasPrefix(arg, "--brands="):
			brandsFile = strings.TrimPrefix(arg, "--brands=")
		case strings.HasPrefix(arg, "--issuers="):
			issuersFile = strings.TrimPrefix(arg, "--issuers=")
		case arg == "--stdin":
			useStdin = true
		default:
			numbers = append(numbers, arg)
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

	brands := LoadBrands(brandsFile)
	issuers := LoadIssuers(issuersFile)

	for i, number := range numbers {
		printCardInformation(number, brands, issuers)
		if i != len(numbers)-1 {
			fmt.Println()
		}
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

// LoadBrands reads brands from a file.
func LoadBrands(filename string) []Brand {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening brands file: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Error closing brands file: %v\n", err)
		}
	}()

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

// LoadIssuers reads issuers from a file.
func LoadIssuers(filename string) []Issuer {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening issuers file: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := file.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Error closing issuers file: %v\n", err)
		}
	}()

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

	valid := utils.LuhnCheck(number)
	if !valid {
		fmt.Println("Correct: no")
		fmt.Println("Card Brand: -")
		fmt.Println("Card Issuer: -")
		return
	}

	fmt.Println("Correct: yes")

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
