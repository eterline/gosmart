package adapters

import (
	"encoding/json"
	"fmt"
	"os"
)

// PrintJSON serializes value to JSON and writes it to stdout.
func PrintJSON(value any, format bool) error {
	encoder := json.NewEncoder(os.Stdout)
	if format {
		encoder.SetIndent("", " ")
	}
	return encoder.Encode(value)
}

// PrintError writes an error message to stderr.
func PrintError(err error) bool {
	if err == nil {
		return false
	}
	_, _ = fmt.Fprintf(os.Stderr, "error: %s\n", err.Error())
	return true
}

// FatalError writes an error message to stderr and exits with status code 1.
func FatalError(err error) {
	if PrintError(err) {
		os.Exit(1)
	}
}
