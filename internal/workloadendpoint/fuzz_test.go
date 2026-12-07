package workloadendpoint_test

import (
	"testing"

	"github.com/dyokto/spiffe-compliance-checker/internal/report"
	"github.com/dyokto/spiffe-compliance-checker/internal/workloadendpoint"
)

func FuzzCheck(f *testing.F) {
	for _, seed := range []string{
		"unix:///path/to/endpoint.sock",
		"unix:/run/spire/agent.sock",
		"tcp://127.0.0.1:8000",
		"tcp://[::1]:8000",
		"tcp://[fe80::1%25eth0]:8000",
		"tcp://fe80::1:8000",
		"/tmp/agent.sock",
		"",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		workloadendpoint.Check(&report.Report{}, input)
	})
}
