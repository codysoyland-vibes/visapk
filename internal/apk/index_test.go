package apk

import (
	"fmt"
	"testing"
)

func TestParseIndexLive(t *testing.T) {
	repo := NewRepository("https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64")
	pkgs, err := repo.LoadPackages()
	if err != nil {
		t.Fatalf("LoadPackages: %v", err)
	}

	if len(pkgs) == 0 {
		t.Fatal("expected packages, got 0")
	}

	fmt.Printf("Loaded %d packages\n", len(pkgs))
	for i, pkg := range pkgs {
		if i >= 5 {
			break
		}
		fmt.Printf("  %s (v%s) - %s\n", pkg.Name, pkg.Version, pkg.Description)
	}
}
