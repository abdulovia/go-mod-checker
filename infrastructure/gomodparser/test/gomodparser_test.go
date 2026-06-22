package test

import (
	"errors"
	"testing"

	"github.com/abdulovia/go-mod-checker/infrastructure/gomodparser"
)

func TestParse(t *testing.T) {
	info, deps, err := gomodparser.New().Parse("testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info.Name != "github.com/example/project" {
		t.Errorf("module name = %q", info.Name)
	}
	if info.GoVersion != "1.21" {
		t.Errorf("go version = %q", info.GoVersion)
	}

	if len(deps) != 2 {
		t.Fatalf("expected 2 direct deps, got %d", len(deps))
	}
	if deps[0].Name != "github.com/direct/one" || deps[0].CurrentVersion != "v1.2.0" {
		t.Errorf("dep[0] = %+v", deps[0])
	}
}

func TestParseNoGoModule(t *testing.T) {
	_, _, err := gomodparser.New().Parse(t.TempDir())
	if !errors.Is(err, gomodparser.ErrNoGoModule) {
		t.Fatalf("expected ErrNoGoModule, got %v", err)
	}
}
