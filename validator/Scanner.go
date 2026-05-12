// Package validator provides a Scanner struct that reads lines from a file and stores them in a slice of strings. The NewScanner function initializes a new Scanner instance, and the ScanTokens method reads lines from the provided file and appends them to the lines slice.
package validator

import (
	"bufio"
	"os"
)

type Scanner struct {
	lines []string
}

func NewScanner() Scanner {
	return Scanner{}
}

func (scanner *Scanner) ScanTokens(file *os.File) {
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		line := scan.Text()
		scanner.lines = append(scanner.lines, line)
	}
}
