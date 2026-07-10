package main

import (
	"fmt"
	"os"

	"github.com/aknabi/chatx/internal/app"
)

var version = "dev"

func main() {
	if err := app.Run(os.Args[1:], version, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
