package bundlemap_test

import (
	"testing"

	"github.com/dyokto/spiffe-compliance-checker/internal/bundlemap"
	"github.com/dyokto/spiffe-compliance-checker/internal/report"
)

// FuzzCheck drives bundlemap.Check over a bundle map read from outside the
// process. The walk over trust_domains and its keys is hand-written rather than
// encoding/json alone -- it catches repeated trust domain keys, which the
// decoder would otherwise silently collapse -- so the bytes reach code that a
// round-trip through a struct would never exercise.
//
// Only the absence of a panic is asserted: a malformed map is a legitimate
// outcome and is reported through the Report rather than returned as an error.
func FuzzCheck(f *testing.F) {
	// Appendix B's example map, minus the x5c blob, so the corpus starts on a
	// valid entry rather than at random bytes.
	f.Add([]byte(`{
		"trust_domains": {
			"example.com": {
				"spiffe_sequence": 12035488,
				"keys": [
					{"kty": "RSA", "kid": "jwt-1", "use": "jwt-svid", "n": "abc", "e": "AQAB"}
				]
			}
		}
	}`))
	f.Add([]byte(`{"spiffe_sequence": 1}`))
	f.Add([]byte(`{"trust_domains": {}}`))
	f.Add([]byte(`{"trust_domains": {"a": {}, "a": {}}}`)) // the repeated-key case
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(_ *testing.T, raw []byte) {
		_ = bundlemap.Check(&report.Report{}, raw)
	})
}
