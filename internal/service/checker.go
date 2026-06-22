package service

import (
	"context"

	"golang.org/x/mod/semver"

	"github.com/abdulovia/go-mod-checker/internal/entity"
)

type (
	Checker struct {
		cloner   Cloner
		parser   Parser
		resolver VersionResolver
	}
	Cloner interface {
		Clone(ctx context.Context, url string) (string, func(), error)
	}
	Parser interface {
		Parse(dir string) (entity.ModuleInfo, []entity.Dependency, error)
	}
	VersionResolver interface {
		Latest(ctx context.Context, modulePath string) (string, error)
	}
)

func NewChecker(cloner Cloner, parser Parser, resolver VersionResolver) *Checker {
	return &Checker{cloner: cloner, parser: parser, resolver: resolver}
}

func (c *Checker) Check(ctx context.Context, repoURL string) (entity.CheckerResult, error) {
	dir, cleanup, err := c.cloner.Clone(ctx, repoURL)
	defer cleanup()
	if err != nil {
		return entity.CheckerResult{}, err
	}

	info, deps, err := c.parser.Parse(dir)
	if err != nil {
		return entity.CheckerResult{}, err
	}

	var updatable []entity.Dependency
	for _, dep := range deps {
		latest, err := c.resolver.Latest(ctx, dep.Name)
		if err != nil {
			continue
		}
		if semver.IsValid(latest) && semver.Compare(dep.CurrentVersion, latest) < 0 {
			dep.LatestVersion = latest
			updatable = append(updatable, dep)
		}
	}

	return entity.CheckerResult{Module: info, Dependencies: updatable}, nil
}
