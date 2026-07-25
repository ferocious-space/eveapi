package sde_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ferocious-space/eveapi/internal/pkg/yamlparser"
)

// TestSDEArchiveParses walks every file in the extracted static data export and
// fails if any of them cannot be turned into a Go type.
//
// This is the regression guard for CCP reshaping the archive: files with UUID
// keys, dotted keys, or previously unseen value shapes used to panic the parser
// outright, which killed the whole generation run rather than one file.
//
// Requires ./testing to be populated (any `make Generate` or TestDownloadSDE
// leaves it there) and, because it parses every file including the ~220MB
// mapMoons.yaml, several GB of memory. Skipped in -short mode.
func TestSDEArchiveParses(t *testing.T) {
	if testing.Short() {
		t.Skip("SDE archive parse skipped in -short mode (needs the archive and several GB of RAM)")
	}

	const workDir = "../testing"
	entries, err := os.ReadDir(workDir)
	if err != nil {
		t.Skipf("SDE not extracted at %s; run `make Generate` first: %v", workDir, err)
	}

	var files []string
	for _, e := range entries {
		// _sde.yaml is build metadata, skipped by the generator too.
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		files = append(files, e.Name())
	}
	if len(files) == 0 {
		t.Skipf("no SDE yaml files in %s; run `make Generate` first", workDir)
	}
	sort.Strings(files)

	parse := func(path string) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic: %v", r)
			}
		}()
		_, err = yamlparser.ParseFile(path)
		return err
	}

	for _, name := range files {
		if err := parse(filepath.Join(workDir, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	t.Logf("parsed %d SDE files", len(files))
}
