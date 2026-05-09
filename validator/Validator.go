// Package validator provides a simple interface for validating data. It can be extended to include various validation rules and logic as needed.
package validator

import (
	"fmt"
	"os"
)

type Validator struct {
	hadError bool
}

func NewValidator() Validator {
	return Validator{false}
}

func (validator *Validator) Validate(args []string) {
	if len(args) > 1 {
		fmt.Println("Only one script can be validated at a time.")
		os.Exit(1)
	}

	if len(args) == 1 {
		validator.runFile(args[0])
	}
}

func (validator *Validator) runFile(filename string) {
	fmt.Printf("Validating file: %s\n", filename)
}
