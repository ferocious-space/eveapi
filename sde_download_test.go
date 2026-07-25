package eveapi_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/ferocious-space/eveapi"
)

// TestDownloadSDE fetches and extracts the live SDE archive. It downloads
// roughly 100MB, so it is skipped in -short mode.
func TestDownloadSDE(t *testing.T) {
	if testing.Short() {
		t.Skip("SDE download skipped in -short mode")
	}
	dir := t.TempDir()
	if err := eveapi.DownloadSDE(&http.Client{}, dir, true); err != nil {
		t.Fatalf("DownloadSDE: %v", err)
	}
	for _, name := range []string{"types.yaml", "mapRegions.yaml", "blueprints.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("expected %s in extracted archive: %v", name, err)
		}
	}
}
