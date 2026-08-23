package main

import (
	"os"

	"github.com/lacsar712/brewferm/internal/app"
)

func main() {
	os.Exit(app.RunCLI())
}