package main

import (
	"context"
	"fmt"
	"os"

	"github.com/abdulovia/go-mod-checker/app"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-mod-checker <git-repository-url>")
		os.Exit(2)
	}

	if err := app.New().Run(context.Background(), os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
