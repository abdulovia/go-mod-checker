package gomodparser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"

	"github.com/abdulovia/go-mod-checker/internal/entity"
)

var ErrNoGoModule = errors.New("repository does not contain a Go module")

type Parser struct{}

func New() Parser {
	return Parser{}
}

func (Parser) Parse(dir string) (entity.ModuleInfo, []entity.Dependency, error) {
	path := filepath.Join(dir, "go.mod")

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return entity.ModuleInfo{}, nil, ErrNoGoModule
	}
	if err != nil {
		return entity.ModuleInfo{}, nil, fmt.Errorf("read go.mod: %w", err)
	}

	f, err := modfile.Parse(path, data, nil)
	if err != nil {
		return entity.ModuleInfo{}, nil, fmt.Errorf("parse go.mod: %w", err)
	}

	info := entity.ModuleInfo{Name: f.Module.Mod.Path}
	if f.Go != nil {
		info.GoVersion = f.Go.Version
	}

	var deps []entity.Dependency
	for _, r := range f.Require {
		if r.Indirect {
			continue
		}
		deps = append(deps, entity.Dependency{
			Name:           r.Mod.Path,
			CurrentVersion: r.Mod.Version,
		})
	}

	return info, deps, nil
}
