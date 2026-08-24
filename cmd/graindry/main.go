package main

import (
	"os"

	"github.com/lacsar712/gaslique/internal/app"
)

func main() {
	os.Exit(app.RunCLI())
}
