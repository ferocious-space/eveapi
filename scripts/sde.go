//go:build ignore

package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-openapi/inflect"

	"github.com/ferocious-space/eveapi"
	"github.com/ferocious-space/eveapi/internal/pkg/yamlparser"
)

// sdeParallel bounds concurrent parses. mapMoons.yaml alone peaks near 7.5GB
// of resident memory, so this must stay small.
const sdeParallel = 2

func sdegen() {
	const workDir = "./testing"

	if err := eveapi.DownloadSDE(&http.Client{}, workDir, true); err != nil {
		fmt.Println("downloading SDE:", err)
		return
	}

	entries, err := os.ReadDir(workDir)
	if err != nil {
		fmt.Println("reading SDE dir:", err)
		return
	}

	var (
		wait     sync.WaitGroup
		parallel = make(chan struct{}, sdeParallel)
		mu       sync.Mutex
		failures []string
	)

	type job struct{ path, typeName string }
	var jobs []job
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		// _sde.yaml holds build metadata as a struct, not a map[int32]T.
		if strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		base := entry.Name()
		jobs = append(jobs, job{
			path: filepath.Join(workDir, base),
			typeName: inflect.Capitalize(
				inflect.Camelize(strings.TrimSuffix(base, filepath.Ext(base))),
			),
		})
	}

	// Every file is generated independently into package sde, so one file's
	// nested types must not collide with another file's element type name.
	elementNames := make([]string, 0, len(jobs))
	for _, j := range jobs {
		singular, _ := yamlparser.NameForType(j.typeName)
		elementNames = append(elementNames, singular)
	}

	for _, j := range jobs {
		parallel <- struct{}{}
		wait.Add(1)
		go func(j job) {
			defer func() { <-parallel }()
			defer wait.Done()

			path := j.path
			base := filepath.Base(path)
			// The parser builds Go types from third-party data and can panic on
			// shapes it cannot express. Contain it so one bad file does not take
			// down the whole generation run.
			defer func() {
				if r := recover(); r != nil {
					mu.Lock()
					failures = append(failures, fmt.Sprintf("%s: panic: %v", base, r))
					mu.Unlock()
				}
			}()

			typeName := j.typeName
			fmt.Println("generating", typeName, "from", base)

			typeInterface, err := yamlparser.ParseFile(path)
			if err != nil {
				mu.Lock()
				failures = append(failures, fmt.Sprintf("%s: parse: %v", base, err))
				mu.Unlock()
				return
			}
			file, err := yamlparser.GenerateType(
				typeInterface, typeName,
				"github.com/ferocious-space/eveapi/sde", "sde",
				elementNames...,
			)
			if err != nil {
				mu.Lock()
				failures = append(failures, fmt.Sprintf("%s: generate: %v", base, err))
				mu.Unlock()
				return
			}
			if err := os.WriteFile(
				filepath.Join("./sde", typeName+".go"), file, os.ModePerm,
			); err != nil {
				mu.Lock()
				failures = append(failures, fmt.Sprintf("%s: write: %v", base, err))
				mu.Unlock()
			}
		}(j)
	}
	wait.Wait()

	for _, f := range failures {
		fmt.Println("FAILED", f)
	}
	if len(failures) > 0 {
		fmt.Printf("%d of the SDE files failed\n", len(failures))
	}
}
