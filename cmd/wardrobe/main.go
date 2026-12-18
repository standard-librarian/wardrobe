package main

import (
	"os"

	"github.com/standard-librarian/wardrobe/internal/cli"
)

func main() {
	os.Exit(cli.DefaultApp().Run(os.Args[1:]))
}
