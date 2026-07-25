package esi_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/ferocious-space/eveapi/esi"
)

// TestLiveCompatibilityDate proves the X-Compatibility-Date header is applied.
// /meta/status exists only at recent compatibility dates, so a client without
// the header gets 404 while a pinned client gets 200.
func TestLiveCompatibilityDate(t *testing.T) {
	if testing.Short() {
		t.Skip("live ESI test skipped in -short mode")
	}
	ctx := context.Background()

	pinned, err := esi.NewClientWithResponses(
		esi.DefaultServer,
		esi.WithCompatibilityDate(esi.CompatibilityDate),
	)
	if err != nil {
		t.Fatalf("pinned client: %v", err)
	}
	bare, err := esi.NewClientWithResponses(esi.DefaultServer)
	if err != nil {
		t.Fatalf("bare client: %v", err)
	}

	got, err := pinned.GetMetaStatusWithResponse(ctx, nil)
	if err != nil {
		t.Fatalf("pinned GetMetaStatus: %v", err)
	}
	if got.HTTPResponse.StatusCode != http.StatusOK {
		t.Errorf("pinned /meta/status = %d, want 200", got.HTTPResponse.StatusCode)
	}

	none, err := bare.GetMetaStatusWithResponse(ctx, nil)
	if err != nil {
		t.Fatalf("bare GetMetaStatus: %v", err)
	}
	if none.HTTPResponse.StatusCode != http.StatusNotFound {
		t.Errorf("bare /meta/status = %d, want 404 (header not being applied?)",
			none.HTTPResponse.StatusCode)
	}
}
