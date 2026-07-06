// Package main is the entry point for the credit card tool.
package main

import (
	"creditcard/internal/generate"
	"creditcard/internal/information"
	"creditcard/internal/issue"
	"creditcard/internal/validate"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: creditcard <command> [arguments]")
		fmt.Println("Commands: validate, generate, information, issue")
		os.Exit(1)
	}

	command := os.Args[1]

	for i := 2; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "generate" || arg == "information" || arg == "validate" {
			fmt.Fprintln(os.Stderr, "Error: bad command format")
			os.Exit(1)
		}
	}

	switch command {
	case "validate":
		validate.ValidateCommand(os.Args[2:])
	case "generate":
		generate.GenerateCommand(os.Args[2:])
	case "information":
		information.InformationCommand(os.Args[2:])
	case "issue":
		issue.IssueCommand(os.Args[2:])
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}
