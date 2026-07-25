package sde_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ferocious-space/eveapi/sde"
)

// TestLoadCategories loads the extracted categories.yaml if present. It relies
// on ./testing being populated by a prior SDE download.
func TestLoadCategories(t *testing.T) {
	path := filepath.Join("..", "testing", "categories.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Skip("categories.yaml not extracted; run the SDE download first")
	}
	// The generator singularizes: categories.yaml -> CategoryMap.
	var m sde.CategoryMap
	if err := m.Load(path); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(m) == 0 {
		t.Fatal("loaded 0 categories")
	}
	// Category 6 is Ship, present in every SDE build.
	if got := m.Get(6); got == nil {
		t.Error("category 6 (Ship) not found")
	}
}
