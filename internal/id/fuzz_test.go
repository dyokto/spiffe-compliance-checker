package id_test

import (
	"testing"

	"github.com/dyokto/spiffe-compliance-checker/internal/id"
	"github.com/dyokto/spiffe-compliance-checker/internal/report"
)

// FuzzCheck asserts only that Check does not panic: a malformed input is
// reported through the Report.
func FuzzCheck(f *testing.F) {
	for _, seed := range []string{
		"spiffe://example.com/payments/web-fe",
		"spiffe://example.com",
		"spiffe://user@example.com:8443/foo",
		"spiffe://example.com:/foo",
		"spiffe://Example.com/foo//bar/../%20/",
		"spiffe://example.com/foo?q#f",
		"https://example.com/foo",
		"",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(_ *testing.T, input string) {
		id.Check(&report.Report{}, input)
	})
}
