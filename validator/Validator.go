// Package validator provides a simple interface for validating data. It can be extended to include various validation rules and logic as needed.
package validator

import (
	"fmt"
	"os"
	"path/filepath"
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
	ext := filepath.Ext(filename)
	if ext != ".env" {
		fmt.Printf("Error: %s is not a .env file.\n", filename)
		os.Exit(1)
	}

	path, err := os.Getwd()
	check(err)

	f := filepath.Join(path, filename)
	fmt.Printf("Validating file: %s\n", f)
	file, err := os.Open(f)
	check(err)
	defer file.Close()

	validator.run(file)
}

func (validator *Validator) run(file *os.File) {
	scanner := NewScanner()
	scanner.ScanTokens(file)
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
