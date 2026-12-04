# shellcheck shell=bash
# Sourced, hidden, at the start of demo/demo.tape: builds scc into a
# throwaway directory, puts it first on PATH, and generates two self-signed
# X.509-SVIDs for spiffe://example.org/payments with openssl. scc prints no
# key, serial or date, so fresh keys give the same frames on every render.
# Build output goes to build.log: on a cold module cache "go: downloading"
# lines would scroll the SETUP_OK marker out of what the tape waits on.
demo_dir=$(mktemp -d "${TMPDIR:-/tmp}/scc-demo.XXXXXX")
go build -o "$demo_dir/scc" ./cmd/scc >>"$demo_dir/build.log" 2>&1 || { tail -20 "$demo_dir/build.log"; return 1; }
export PATH="$demo_dir:$PATH"
demo_svid() {
  openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes \
    -keyout /dev/null -out "$demo_dir/$1" -days 1 -subj "/O=demo" \
    -addext "basicConstraints=critical,CA:FALSE" -addext "keyUsage=$2" \
    -addext "subjectAltName=$3" -addext "extendedKeyUsage=$4" 2>/dev/null
}
# Two URI SANs, Key Usage not critical, serverAuth without clientAuth.
demo_svid payments-bad.pem digitalSignature \
  URI:spiffe://example.org/payments,URI:spiffe://example.org/billing \
  serverAuth || return 1
demo_svid payments.pem critical,digitalSignature \
  URI:spiffe://example.org/payments serverAuth,clientAuth || return 1
cd "$demo_dir" || return 1
export PS1='\[\e[38;2;255;91;20m\]$\[\e[0m\] '
demo_cleanup() { cd - >/dev/null && rm -rf "$demo_dir"; }
