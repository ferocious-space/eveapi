package esi_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/ferocious-space/eveapi/esi"
)

// TestPinnedCompatibilityDateStillOffered fails once ESI stops offering the
// date this client is generated against. CCP aims for roughly a year of
// backwards compatibility, so a pin eventually falls out of support; when that
// happens requests silently resolve against a different date rather than
// erroring, which is the failure mode this guards.
func TestPinnedCompatibilityDateStillOffered(t *testing.T) {
	if testing.Short() {
		t.Skip("network test skipped in -short mode")
	}

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get(
		"https://esi.evetech.net/meta/compatibility-dates")
	if err != nil {
		t.Fatalf("fetching compatibility dates: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("compatibility dates: HTTP %d", resp.StatusCode)
	}

	var body struct {
		CompatibilityDates []string `json:"compatibility_dates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decoding compatibility dates: %v", err)
	}
	if len(body.CompatibilityDates) == 0 {
		t.Fatal("ESI returned no compatibility dates")
	}

	for _, d := range body.CompatibilityDates {
		if d == esi.CompatibilityDate {
			return
		}
	}
	t.Errorf("pinned compatibility date %s is no longer offered by ESI; offered: %v\n"+
		"regenerate with `make Downloads && make Generate`",
		esi.CompatibilityDate, body.CompatibilityDates)
}
