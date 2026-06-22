package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/abdulovia/go-mod-checker/infrastructure/gitcloner"
	"github.com/abdulovia/go-mod-checker/infrastructure/gomodparser"
	"github.com/abdulovia/go-mod-checker/infrastructure/proxy"
	"github.com/abdulovia/go-mod-checker/internal/entity"
	"github.com/abdulovia/go-mod-checker/internal/service"
)

type App struct {
	checker *service.Checker
}

func New() *App {
	return &App{
		checker: service.NewChecker(gitcloner.New(), gomodparser.New(), proxy.NewClient("", nil)),
	}
}

func (a *App) Run(ctx context.Context, repoURL string) error {
	result, err := a.checker.Check(ctx, repoURL)
	if errors.Is(err, gomodparser.ErrNoGoModule) {
		fmt.Println("\nRepository does not contain a Go module (go.mod not found).")
		return nil
	}
	if err != nil {
		return err
	}

	printResult(result)
	return nil
}

func printResult(r entity.CheckerResult) {
	goVersion := r.Module.GoVersion
	if goVersion == "" {
		goVersion = "(unspecified)"
	}

	fmt.Printf("\nModule:  %s\n", r.Module.Name)
	fmt.Printf("Go:      %s\n\n", goVersion)

	if len(r.Dependencies) == 0 {
		fmt.Println("All direct dependencies are up to date.")
		return
	}

	fmt.Printf("Updatable dependencies (%d):\n", len(r.Dependencies))
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, d := range r.Dependencies {
		fmt.Fprintf(w, "  %s\t%s\t->\t%s\n", d.Name, d.CurrentVersion, d.LatestVersion)
	}
	_ = w.Flush()
}
