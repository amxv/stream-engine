package main

import (
	"errors"
	"fmt"
	"github.com/amxv/stream-engine/internal/app"
	"os"
)

func main() {
	if err := app.Run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		if errors.Is(err, app.ErrInput) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
