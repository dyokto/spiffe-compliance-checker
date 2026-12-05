package jwtsvid_test

import (
	"encoding/base64"
	"strconv"
	"testing"
	"time"

	"github.com/dyokto/spiffe-compliance-checker/internal/jwtsvid"
	"github.com/dyokto/spiffe-compliance-checker/internal/report"
)

// FuzzCheck asserts that Check never panics, whatever string it is given.
func FuzzCheck(f *testing.F) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	exp := time.Now().Add(time.Hour).Unix()

	f.Add(enc(`{"alg":"RS256","typ":"JWT","kid":"k1"}`) + "." +
		enc(`{"sub":"spiffe://example.com/web","aud":["reports"],"exp":`+strconv.FormatInt(exp, 10)+`}`) + ".sig")
	f.Add(enc(`{"alg":"none"}`) + "." + enc(`{"sub":"spiffe://example.com/a"}`) + ".sig")
	f.Add(enc(`{"alg":"ES256"}`) + "." + enc(`{"aud":["x"]}`) + ".sig")
	f.Add(`{"protected":"...","payload":"...","signature":"..."}`)
	f.Add("")
	f.Add("..")
	f.Add("a.b")
	f.Add("a.b.c.d")
	f.Add("!!!.@@@.###")

	f.Fuzz(func(_ *testing.T, token string) {
		jwtsvid.Check(&report.Report{}, token)
	})
}
