package test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abdulovia/go-mod-checker/infrastructure/proxy"
)

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/github.com/!sirupsen/logrus/@latest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Write([]byte(`{"Version":"v1.9.3"}`))
	}))
	defer srv.Close()

	c := proxy.NewClient(srv.URL, srv.Client())
	got, err := c.Latest(context.Background(), "github.com/Sirupsen/logrus")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "v1.9.3" {
		t.Errorf("got %q, want v1.9.3", got)
	}
}

func TestLatestNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := proxy.NewClient(srv.URL, srv.Client())
	if _, err := c.Latest(context.Background(), "github.com/missing/mod"); err == nil {
		t.Fatal("expected error for 404 response")
	}
}
