package test

import (
	"context"
	"errors"
	"testing"

	"github.com/abdulovia/go-mod-checker/internal/entity"
	"github.com/abdulovia/go-mod-checker/internal/service"
)

type fakeCloner struct {
	cleaned bool
}

func (f *fakeCloner) Clone(ctx context.Context, url string) (string, func(), error) {
	return "dir", func() { f.cleaned = true }, nil
}

type fakeParser struct{}

func (fakeParser) Parse(dir string) (entity.ModuleInfo, []entity.Dependency, error) {
	info := entity.ModuleInfo{Name: "github.com/example/project", GoVersion: "1.21"}
	deps := []entity.Dependency{
		{Name: "github.com/direct/one", CurrentVersion: "v1.2.0"},
		{Name: "github.com/direct/two", CurrentVersion: "v0.5.0"},
	}
	return info, deps, nil
}

type fakeResolver struct {
	latest map[string]string
}

func (f fakeResolver) Latest(ctx context.Context, modulePath string) (string, error) {
	v, ok := f.latest[modulePath]
	if !ok {
		return "", errors.New("not found")
	}
	return v, nil
}

func TestCheckUpdatable(t *testing.T) {
	cloner := &fakeCloner{}
	c := service.NewChecker(cloner, fakeParser{}, fakeResolver{latest: map[string]string{
		"github.com/direct/one": "v1.5.0",
		"github.com/direct/two": "v0.5.0",
	}})

	res, err := c.Check(context.Background(), "any")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cloner.cleaned {
		t.Error("cleanup was not called")
	}
	if res.Module.Name != "github.com/example/project" {
		t.Errorf("module = %q", res.Module.Name)
	}

	if len(res.Dependencies) != 1 {
		t.Fatalf("expected 1 updatable dep, got %d", len(res.Dependencies))
	}
	d := res.Dependencies[0]
	if d.Name != "github.com/direct/one" || d.LatestVersion != "v1.5.0" {
		t.Errorf("unexpected dep: %+v", d)
	}
}

func TestCheckCloneError(t *testing.T) {
	c := service.NewChecker(errCloner{}, fakeParser{}, fakeResolver{})
	if _, err := c.Check(context.Background(), "any"); err == nil {
		t.Fatal("expected clone error")
	}
}

type errCloner struct{}

func (errCloner) Clone(ctx context.Context, url string) (string, func(), error) {
	return "", func() {}, errors.New("boom")
}
