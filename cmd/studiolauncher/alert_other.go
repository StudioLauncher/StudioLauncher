//go:build !windows

package main

import (
	"fmt"
	"os"
)

// showAlert prints the message; a terminal is usually available where the
// launcher is started on Linux.
func showAlert(title, text string) {
	fmt.Fprintf(os.Stderr, "%s\n\n%s\n", title, text)
}

// showInfo prints the message.
func showInfo(title, text string) {
	fmt.Fprintf(os.Stdout, "%s\n\n%s\n", title, text)
}
