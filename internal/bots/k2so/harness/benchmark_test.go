package harness

import (
	"bytes"
	"io"
	"net"
	"path/filepath"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/brokerwire"
)

// BenchmarkBrokerWireRoundTrip measures Unix-socket broker request/frame
// dispatch overhead against the declared < 25 ms p95 k2so shim budget (PF-1, PF-6).
func BenchmarkBrokerWireRoundTrip(b *testing.B) {
	sock := filepath.Join(b.TempDir(), "broker.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	go func() {
		_ = brokerwire.Serve(ln, func(req brokerwire.Request, stdout, _ io.Writer) int {
			_, _ = stdout.Write([]byte("ok\n"))
			return 0
		})
	}()

	var stdout, stderr bytes.Buffer
	req := brokerwire.Request{Op: "ping", Args: []string{"--check"}}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stdout.Reset()
		stderr.Reset()
		code, err := brokerwire.Call(sock, req, &stdout, &stderr)
		if err != nil || code != 0 {
			b.Fatalf("call failed: code=%d err=%v", code, err)
		}
	}
}
