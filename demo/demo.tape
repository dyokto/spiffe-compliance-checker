# The README demo. Render with demo/render.sh (vhs v0.12.1); the theme and
# shared settings come from demo/style/. Set lines go first: vhs ignores a
# Set that comes after any other command. The height fits the 21-check pass
# without scrolling the command off the screen.
Set Height 920
Require go
Require openssl

# Build scc and generate two X.509-SVIDs out of sight. The marker is split
# with quotes so it only appears in the command's output, never in the typed
# line. A failed setup never prints it, so the render fails.
Hide
Type `source demo/setup.sh && echo "SETUP""_OK"`
Enter
Wait+Screen@300s /SETUP_OK/
Type "clear"
Enter
Sleep 300ms
Show

# An uppercase trust domain and a trailing slash: each FAIL cites the
# SPIFFE-ID.md section it breaks.
Type "scc id 'spiffe://Example.com/payments/'"
Sleep 600ms
Enter
Wait
Sleep 5s
Hide
Type "clear"
Enter
Sleep 300ms
Show

# A leaf certificate with two URI SANs, a non-critical Key Usage and
# serverAuth only.
Type "scc x509-svid payments-bad.pem"
Sleep 600ms
Enter
Wait
Sleep 5s
Hide
Type "clear"
Enter
Sleep 300ms
Show

# The same identity issued correctly: every X509-SVID.md and SPIFFE-ID.md
# clause passes.
Type "scc x509-svid payments.pem"
Sleep 600ms
Enter
Wait
Sleep 4s

Hide
Type "demo_cleanup"
Enter
