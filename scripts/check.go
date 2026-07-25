//go:build ignore

/*
 *    Copyright 2021 FerociousBite and Contributors
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

// Command check reports whether the committed ESI client and SDE types have
// fallen behind upstream. It downloads nothing large: two small JSON documents
// and no archive. Exits 1 when either source has moved.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"time"

	"github.com/ferocious-space/eveapi/esi"
	"github.com/ferocious-space/eveapi/sde"
)

const (
	compatDatesURL = "https://esi.evetech.net/meta/compatibility-dates"
	changelogURL   = "https://esi.evetech.net/meta/changelog"
	sdeManifestURL = "https://developers.eveonline.com/static-data/tranquility/latest.jsonl"
)

func getJSON(url string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Compatibility-Date", esi.CompatibilityDate)
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type change struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// checkESI compares the pinned compatibility date against what ESI now offers,
// and lists the changelog entries published since the pin.
func checkESI() (drift bool, err error) {
	var dates struct {
		CompatibilityDates []string `json:"compatibility_dates"`
	}
	if err := getJSON(compatDatesURL, &dates); err != nil {
		return false, err
	}
	if len(dates.CompatibilityDates) == 0 {
		return false, fmt.Errorf("no compatibility dates returned")
	}
	sorted := append([]string(nil), dates.CompatibilityDates...)
	sort.Strings(sorted)
	newest := sorted[len(sorted)-1]

	pinnedOffered := false
	for _, d := range sorted {
		if d == esi.CompatibilityDate {
			pinnedOffered = true
			break
		}
	}

	status := "current"
	if newest != esi.CompatibilityDate {
		status = "DRIFT"
		drift = true
	}
	fmt.Printf("ESI  pinned %s -> newest %s  %s\n", esi.CompatibilityDate, newest, status)
	if !pinnedOffered {
		fmt.Printf("     WARNING: pinned date is no longer offered by ESI\n")
		drift = true
	}

	var log struct {
		Changelog map[string][]change `json:"changelog"`
	}
	if err := getJSON(changelogURL, &log); err != nil {
		return drift, err
	}
	newer := []string{}
	for date := range log.Changelog {
		if date > esi.CompatibilityDate {
			newer = append(newer, date)
		}
	}
	sort.Strings(newer)
	if len(newer) > 0 {
		fmt.Printf("     changelog since %s:\n", esi.CompatibilityDate)
		for _, date := range newer {
			for _, c := range log.Changelog[date] {
				fmt.Printf("       %s  %-7s %s %s\n", date, c.Type, c.Method, c.Path)
				if c.Description != "" {
					fmt.Printf("                        %s\n", c.Description)
				}
			}
		}
	}
	return drift, nil
}

// checkSDE compares the build recorded in sde/build.gen.go against the export
// CCP currently publishes.
func checkSDE() (drift bool, err error) {
	var manifest struct {
		BuildNumber int    `json:"buildNumber"`
		ReleaseDate string `json:"releaseDate"`
	}
	if err := getJSON(sdeManifestURL, &manifest); err != nil {
		return false, err
	}
	status := "current"
	if manifest.BuildNumber != sde.Build {
		status = "DRIFT"
		drift = true
	}
	fmt.Printf("SDE  local build %d -> latest %d  %s\n", sde.Build, manifest.BuildNumber, status)
	if drift {
		fmt.Printf("     released %s (local %s)\n", manifest.ReleaseDate, sde.BuildDate)
	}
	return drift, nil
}

func main() {
	esiDrift, err := checkESI()
	if err != nil {
		fmt.Fprintln(os.Stderr, "checking ESI:", err)
		os.Exit(2)
	}
	fmt.Println()
	sdeDrift, err := checkSDE()
	if err != nil {
		fmt.Fprintln(os.Stderr, "checking SDE:", err)
		os.Exit(2)
	}

	fmt.Println()
	if esiDrift || sdeDrift {
		fmt.Println("upstream has moved; run `make Downloads && make Generate` to regenerate")
		os.Exit(1)
	}
	fmt.Println("up to date")
}
