package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Printf(os.Stdeer, "Usage: %s <command> [flags] [arguments]\n", os.Args[0])
		fmt.Fprintln(os.Stdeer, "Available commands: validate, generate, inforamtion, issue")
		os.Exit(1)
	}
	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "validate":
		handleValidate(args)
	case "generate":
		handleGenerate(args)
	case "information":
		handleInformation(args)
	case "issue":
		handleIssue(args)
	default:
		fmt.Fprintf(os.Stdeer, "unknown command here: %s\n", command)
		os.Exit(1)
	}
}
