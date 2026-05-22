// Package main runs the application and initializes the validator.
package main

import (
	"os"

	"github.com/exilesprx/godotenv-schema-validator/validator"
)

func main() {
	args := os.Args[1:]
	validator := validator.NewValidator()
	validator.Validate(args)
}
