// Package brokerwire is the single wire contract between a process inside a
// k2so harness sandbox and its Session's broker (TY-1). A connection carries
// one request as a JSON line, then frames of output until a frame is done.
package brokerwire

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
)

const (
	// SocketEnv names the broker socket inside a sandbox.
	SocketEnv = "C3PO_BROKER"
	// K2SOSocketEnv is the preferred Millennium Falcon alias accepted by Socket().
	K2SOSocketEnv = "K2SO_BROKER"
	// SessionEnv names the Session inside a sandbox.
	SessionEnv = "C3PO_SESSION"
	// K2SOSessionEnv is the preferred Millennium Falcon alias.
	K2SOSessionEnv = "K2SO_SESSION"
	// SuperSocketEnv names the broker of an unconfined super-session agent.
	SuperSocketEnv = "C3PO_SUPER_BROKER"
	// K2SOSuperSocketEnv is the preferred Millennium Falcon alias.
	K2SOSuperSocketEnv = "K2SO_SUPER_BROKER"
	// RootSocketEnv is the earlier name of SuperSocketEnv.
	RootSocketEnv = "C3PO_ROOT_BROKER"
	// K2SORootSocketEnv is the preferred Millennium Falcon alias.
	K2SORootSocketEnv = "K2SO_ROOT_BROKER"
)

// Request is one thing a sandboxed process asks its broker to do.
type Request struct {
	Op    string   `json:"op"`
	Args  []string `json:"args,omitempty"`
	Dir   string   `json:"dir,omitempty"`
	Stdin []byte   `json:"stdin,omitempty"`
}

// Frame is output from the broker. The last frame is Done and carries the
// exit status.
type Frame struct {
	Stdout []byte `json:"stdout,omitempty"`
	Stderr []byte `json:"stderr,omitempty"`
	Done   bool   `json:"done,omitempty"`
	Code   int    `json:"code,omitempty"`
}

// Handler answers one request. It writes output to stdout and stderr and
// returns the exit status.
type Handler func(req Request, stdout, stderr io.Writer) int

// Socket is the broker socket this process was given, or "" outside a sandbox.
func Socket() string {
	if sock := os.Getenv(SocketEnv); sock != "" {
		return sock
	}
	return os.Getenv(K2SOSocketEnv)
}

// PeerSocket is the broker that answers this process's peer commands: the
// sandbox's broker, or a super/root-session agent's, or "".
func PeerSocket() string {
	if sock := Socket(); sock != "" {
		return sock
	}
	for _, key := range []string{SuperSocketEnv, K2SOSuperSocketEnv, RootSocketEnv, K2SORootSocketEnv} {
		if sock := os.Getenv(key); sock != "" {
			return sock
		}
	}
	return ""
}

// Call sends req to the broker at socket and copies the broker's output to
// stdout and stderr.
func Call(socket string, req Request, stdout, stderr io.Writer) (int, error) {
	conn, err := net.Dial("unix", socket)
	if err != nil {
		return 1, fmt.Errorf("the broker at %s cannot be reached: %w", socket, err)
	}
	defer conn.Close()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return 1, fmt.Errorf("the broker at %s: %w", socket, err)
	}
	dec := json.NewDecoder(conn)
	for {
		var f Frame
		if err := dec.Decode(&f); err != nil {
			return 1, fmt.Errorf("the broker at %s closed before it answered: %w", socket, err)
		}
		_, _ = stdout.Write(f.Stdout)
		_, _ = stderr.Write(f.Stderr)
		if f.Done {
			return f.Code, nil
		}
	}
}

// Serve answers every connection on l with handle until l is closed.
func Serve(l net.Listener, handle Handler) error {
	for {
		conn, err := l.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		go serveConn(conn, handle)
	}
}

func serveConn(conn net.Conn, handle Handler) {
	defer conn.Close()
	var req Request
	if err := json.NewDecoder(conn).Decode(&req); err != nil {
		return
	}
	w := &frames{enc: json.NewEncoder(conn)}
	code := handle(req, stream{w, false}, stream{w, true})
	w.send(Frame{Done: true, Code: code})
}

type frames struct {
	mu  sync.Mutex
	enc *json.Encoder
}

func (w *frames) send(f Frame) {
	w.mu.Lock()
	defer w.mu.Unlock()
	_ = w.enc.Encode(f)
}

type stream struct {
	w      *frames
	stderr bool
}

func (s stream) Write(p []byte) (int, error) {
	data := append([]byte(nil), p...)
	if s.stderr {
		s.w.send(Frame{Stderr: data})
	} else {
		s.w.send(Frame{Stdout: data})
	}
	return len(p), nil
}
