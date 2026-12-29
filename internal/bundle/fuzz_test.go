package bundle_test

import (
	"testing"

	"github.com/dyokto/spiffe-compliance-checker/internal/bundle"
	"github.com/dyokto/spiffe-compliance-checker/internal/report"
)

// FuzzCheck asserts only that Check does not panic: a malformed bundle is
// reported through the Report or returned as an error.
func FuzzCheck(f *testing.F) {
	// A real certificate, so the corpus reaches the checks behind the x5c
	// parser.
	f.Add([]byte(`{
		"spiffe_sequence": 1,
		"spiffe_refresh_hint": 300,
		"keys": [
			{"kty": "RSA", "use": "x509-svid", "x5c": ["` + makeCertB64(f) + `"]},
			{"kty": "RSA", "use": "jwt-svid", "kid": "k1", "n": "abc", "e": "AQAB"}
		]
	}`))
	f.Add([]byte(`{"keys": [{"kty": "EC", "use": "x509-svid", "x5c": ["not base64", 1]}]}`))
	f.Add([]byte(`{"spiffe_sequence": -1, "spiffe_refresh_hint": 1.5, "keys": [null, 1]}`))
	f.Add([]byte(`{"keys": {}}`))
	f.Add([]byte(`{} {}`))
	f.Add([]byte(`null`))
	f.Add([]byte(``))

	f.Fuzz(func(_ *testing.T, raw []byte) {
		_ = bundle.Check(&report.Report{}, raw)
	})
}
