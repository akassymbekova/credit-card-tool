# Credit Card Tool Project

[![Go Version](https://img.shields.io/github/go-mod/go-version/akassymbekova/credit-card-tool)](https://golang.org)
[![CI](https://github.com/akassymbekova/credit-card-tool/actions/workflows/ci.yml/badge.svg)](https://github.com/akassymbekova/credit-card-tool/actions)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A Go-based project for managing credit card operations. This application provides functionality for validating credit card numbers, generating new credit cards, retrieving information about credit cards, and issuing new cards.

## Features

- **Validate:** Checks if a credit card number is valid using Luhn's Algorithm.
- **Generate:** Generate a new random credit card number.
- **Information:** Retrieve details about a credit card.
- **Issue:** Issue a new credit card for a user.

## How to Use

1. **To get started with the project, clone the repository and install dependencies:**

    ```bash
   git clone git@git.platform.alem.school:akkassymb/creditcard.git
   cd creditcard

   go mod tidy

2. **Start the program with `go build -o creditcard .`.**
3. **Provide input as follows:**
   - **Command:** One of the following commands:
     - `validate`: Validates a given credit card number.
     - `generate`: Generates a new random credit card number.
     - `information`: Retrieves information about a credit card.
     - `issue`: Issues a new credit card.

### Examples:

#### 1. Validate a Credit Card Number:
    ./creditcard validate "4400430180300003"

### Output:
    OK

#### 2. Generate a Credit Card numbers by replacing asterisks (*) with digits:
    ./creditcard generate "440043018030****"
### Output:
    4400430180300003
    4400430180300011
    4400430180300029
    ...
    4400430180309988
    4400430180309996
#### 3. Info command provides details about the card based on data:
    ./creditcard information --brands=brands.txt --issuers=issuers.txt "4400430180300003"
### Output:
    4400430180300003
    Correct: yes
    Card Brand: VISA
    Card Issuer: Kaspi Gold
#### 4. Issue command provides details about the card based on data:

 Requirements:
- Pick a random number for the specified brand and issuer.
- Exit with status 1 if there is any error.

    ./creditcard issue --brands=brands.txt --issuers=issuers.txt --brand=VISA --issuer="Kaspi Gold"
### Output:
    4400430180300003

4. Project Structure

credit-card-tool/
├── internal/
│   ├── generate/
│   ├── information/
│   ├── issue/
│   ├── utils/
│   └── validate/
├── txt/
│   ├── brands.txt
│   └── issuers.txt
├── go.mod
├── go.sum
├── main.go
├── .golangci.yml          (linter config)
├── .pre-commit-config.yaml
├── LICENSE
└── README.md

5. Game Rules
- The card management system follows basic rules:

- Validate: A card number is valid if it passes the Luhn algorithm and has the correct format.

- Generate: New credit card numbers are generated randomly within valid ranges for various card types (e.g., VISA, MasterCard).

- Information: Information like card type, expiry date, and balance is returned.

- Issue: Issues a brand-new card with randomly generated data.

6. Author

GitHub: @akassymbekova
Project Link: credit-card-tool