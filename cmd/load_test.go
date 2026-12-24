package cmd //nolint:testpackage

import (
	"context"
	"testing"

	"github.com/grafana/k6registry"
)

func Test_isK6Module(t *testing.T) {
	t.Parallel()

	cases := []struct {
		module string
		want   bool
	}{
		{"go.k6.io/k6", true},
		{"go.k6.io/k6/v2", true},
		{"go.k6.io/k6/v3", true},
		{"go.k6.io/k6/v10", true},
		// v0 and v1 have no major version suffix in Go module paths
		{"go.k6.io/k6/v0", false},
		{"go.k6.io/k6/v1", false},
		// not a version suffix
		{"go.k6.io/k6/extra", false},
		{"go.k6.io/k6/v", false},
		{"go.k6.io/k6/v2.1", false},
		// unrelated modules
		{"github.com/grafana/xk6-faker", false},
		{"go.k6.io/k6extra", false},
	}

	for _, c := range cases {
		t.Run(c.module, func(t *testing.T) {
			t.Parallel()

			if got := isK6Module(c.module); got != c.want {
				t.Errorf("isK6Module(%q) = %v, want %v", c.module, got, c.want)
			}
		})
	}
}

func Test_loadOne_skipsLintForK6(t *testing.T) {
	requireGit(t)
	t.Parallel()

	remote := newTestRemote(t)

	for _, module := range []string{"go.k6.io/k6", "go.k6.io/k6/v2"} {
		t.Run(module, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(context.Background(), cacheDirKey{}, t.TempDir())
			ext := &k6registry.Extension{
				Module: module,
				Repo:   &k6registry.Repository{CloneURL: remote},
			}

			if err := loadOne(ctx, ext, true, nil); err != nil {
				t.Fatalf("loadOne: %v", err)
			}

			if ext.Compliance != nil {
				t.Errorf("expected no compliance checks for %s, got %v", module, ext.Compliance)
			}
		})
	}
}
