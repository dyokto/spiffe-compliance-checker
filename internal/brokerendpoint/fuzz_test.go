package brokerendpoint_test

import (
	"testing"

	"github.com/dyokto/spiffe-compliance-checker/internal/brokerendpoint"
	"github.com/dyokto/spiffe-compliance-checker/internal/report"
)

// FuzzCheck asserts only that Check does not panic: a malformed input is
// reported through the Report.
func FuzzCheck(f *testing.F) {
	for _, seed := range []string{
		"unix:///path/to/endpoint.sock",
		"tcp://127.0.0.1:8000",
		"tcp://broker.example.com.:8443",
		"tcp://[::1]:8443",
		"tcp://[fe80::1%25eth0]:8443",
		"tcp://127.0.0.1:8000/foo",
		"tcp://user@broker..example.com",
		"",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(_ *testing.T, input string) {
		brokerendpoint.Check(&report.Report{}, input)
	})
}
