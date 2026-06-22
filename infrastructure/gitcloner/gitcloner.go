package gitcloner

import (
	"context"
	"fmt"
	"os"
	"strings"

	gogit "github.com/go-git/go-git/v5"
)

type Cloner struct{}

func New() Cloner {
	return Cloner{}
}

func (Cloner) Clone(ctx context.Context, url string) (string, func(), error) {
	url = normalizeURL(url)

	dir, err := os.MkdirTemp("", "go-mod-checker-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { os.RemoveAll(dir) }

	_, err = gogit.PlainCloneContext(ctx, dir, false, &gogit.CloneOptions{
		URL:   url,
		Depth: 1,
	})
	if err != nil {
		return "", cleanup, fmt.Errorf("clone %q: %w", url, err)
	}

	return dir, cleanup, nil
}

func normalizeURL(url string) string {
	if strings.Contains(url, "://") || strings.HasPrefix(url, "git@") {
		return url
	}
	return "https://" + url
}
