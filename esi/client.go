package esi

import (
	"context"
	"net/http"
)

// DefaultServer is the ESI base URL, matching the spec's servers[0].url.
const DefaultServer = "https://esi.evetech.net"

// WithCompatibilityDate sets the X-Compatibility-Date header on every request.
//
// ESI resolves routes against this date. Sending no header is equivalent to
// 2020-01-01, under which routes added since then do not exist.
func WithCompatibilityDate(date string) ClientOption {
	return WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("X-Compatibility-Date", date)
		return nil
	})
}
