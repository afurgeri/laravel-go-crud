package crud

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

func TestInstallCopiesComponentsAndPreservesCustomizations(t *testing.T) {
	cfg := laraveltest.Config()
	cfg.App.BasePath = t.TempDir()
	client := laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Packages: []laravel.Package{Package{}},
	})
	dir := filepath.Join(cfg.App.BasePath, "resources", "js", "components", "crud")

	client.Command("crud:install").AssertSuccessful()
	for _, name := range []string{"ResourceIndex.tsx", "ResourceForm.tsx", "ResourceFilters.tsx", "crud-filters.ts"} {
		want, err := os.ReadFile(filepath.Join("frontend", name))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from the bundled source", name)
		}
	}

	index := filepath.Join(dir, "ResourceIndex.tsx")
	custom := []byte("// Customized by the application\n")
	if err := os.WriteFile(index, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	filters := filepath.Join(dir, "ResourceFilters.tsx")
	if err := os.Remove(filters); err != nil {
		t.Fatal(err)
	}
	client.Command("crud:install").AssertSuccessful().
		AssertErrorOutputContains("Skipped resources/js/components/crud/ResourceIndex.tsx").
		AssertErrorOutputContains("Installed resources/js/components/crud/ResourceFilters.tsx")

	got, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, custom) {
		t.Error("install overwrote the application's ResourceIndex.tsx")
	}
}
