package harness

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Antigravity stores its OAuth token in the desktop Secret Service under these
// exact lookup attributes. The broker's per-Session keyring proxy allows only
// this single item and refuses every other keyring query or D-Bus service.
const (
	agyKeyringService = "gemini"
	agyKeyringUser    = "antigravity"

	secretServicePath    = "/org/freedesktop/secrets"
	secretCollectionPath = "/org/freedesktop/secrets/collection/login"
	secretItemPath       = "/org/freedesktop/secrets/collection/login/1"
	secretSessionPath    = "/org/freedesktop/secrets/session/s1"
	keyringCommandWait   = 15 * time.Second
)

// KeyringBackend reads and writes one scoped keyring item outside the sandbox.
type KeyringBackend interface {
	Get(service, user string) ([]byte, bool, error)
	Set(service, user string, secret []byte) error
}

func (b *Broker) keyringBackend() KeyringBackend {
	if b.Keyring != nil {
		return b.Keyring
	}
	return secretToolKeyring{env: b.Env}
}

type secretToolKeyring struct {
	env []string
}

func (k secretToolKeyring) Get(service, user string) ([]byte, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), keyringCommandWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, "secret-tool", "lookup", "service", service, "username", user)
	cmd.Env = operatorEnv(k.env)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && stdout.Len() == 0 {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("secret-tool lookup: %w", err)
	}
	return stdout.Bytes(), true, nil
}

func (k secretToolKeyring) Set(service, user string, secret []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), keyringCommandWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, "secret-tool", "store", "--label="+user, "service", service, "username", user)
	cmd.Env = operatorEnv(k.env)
	cmd.Stdin = bytes.NewReader(secret)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("secret-tool store: %w", err)
	}
	return nil
}

// startKeyringProxy serves a scoped D-Bus Secret Service socket at sockPath.
func startKeyringProxy(sockPath string, backend KeyringBackend) (net.Listener, error) {
	_ = os.Remove(sockPath)
	l, err := net.Listen("unix", sockPath)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(sockPath, 0o600)
	go serveKeyringProxy(l, backend)
	return l, nil
}

func serveKeyringProxy(l net.Listener, backend KeyringBackend) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		go handleKeyringConn(conn, backend)
	}
}

func handleKeyringConn(conn net.Conn, backend KeyringBackend) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	if !dbusSASLHandshake(br, conn) {
		return
	}
	var outSerial uint32
	for {
		msg, err := readDBusMsg(br)
		if err != nil {
			return
		}
		if msg.msgType != 1 {
			continue
		}
		outSerial++
		reply := dispatchKeyringCall(msg, outSerial, backend)
		if _, err := conn.Write(reply); err != nil {
			return
		}
	}
}

func dbusSASLHandshake(br *bufio.Reader, w io.Writer) bool {
	if _, err := br.ReadByte(); err != nil {
		return false
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return false
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "AUTH":
			_, _ = io.WriteString(w, "REJECTED EXTERNAL\r\n")
		case strings.HasPrefix(trimmed, "AUTH EXTERNAL"):
			_, _ = io.WriteString(w, "OK 0123456789abcdef0123456789abcdef\r\n")
		case strings.HasPrefix(trimmed, "NEGOTIATE_UNIX_FD"):
			_, _ = io.WriteString(w, "ERROR\r\n")
		case trimmed == "BEGIN":
			return true
		default:
			_, _ = io.WriteString(w, "ERROR\r\n")
		}
	}
}

type dbusMsg struct {
	msgType uint8
	serial  uint32
	path    string
	iface   string
	member  string
	dest    string
	body    []byte
}

func readDBusMsg(r io.Reader) (dbusMsg, error) {
	var fixed [16]byte
	if _, err := io.ReadFull(r, fixed[:]); err != nil {
		return dbusMsg{}, err
	}
	if fixed[0] != 'l' {
		return dbusMsg{}, errors.New("unsupported dbus byte order")
	}
	bodyLen := binary.LittleEndian.Uint32(fixed[4:8])
	serial := binary.LittleEndian.Uint32(fixed[8:12])
	hdrLen := binary.LittleEndian.Uint32(fixed[12:16])
	if hdrLen > 1<<20 || bodyLen > 1<<20 {
		return dbusMsg{}, errors.New("dbus message too large")
	}
	pad := padLen(16+int(hdrLen), 8)
	hdrBuf := make([]byte, int(hdrLen)+pad)
	if _, err := io.ReadFull(r, hdrBuf); err != nil {
		return dbusMsg{}, err
	}
	body := make([]byte, bodyLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return dbusMsg{}, err
	}
	msg := dbusMsg{msgType: fixed[1], serial: serial, body: body}
	parseDBusHeaderFields(hdrBuf[:hdrLen], &msg)
	return msg, nil
}

func parseDBusHeaderFields(raw []byte, msg *dbusMsg) {
	dr := &dbusReader{buf: raw}
	for dr.pos < len(dr.buf) {
		dr.align(8)
		if dr.pos >= len(dr.buf) {
			break
		}
		code, ok := dr.byte()
		if !ok {
			return
		}
		sig, ok := dr.sig()
		if !ok {
			return
		}
		switch sig {
		case "o", "s":
			val, ok := dr.str()
			if !ok {
				return
			}
			assignDBusHeader(msg, code, val)
		case "g":
			if _, ok := dr.sig(); !ok {
				return
			}
		case "u":
			if _, ok := dr.u32(); !ok {
				return
			}
		default:
			return
		}
	}
}

func assignDBusHeader(msg *dbusMsg, code uint8, val string) {
	switch code {
	case 1:
		msg.path = val
	case 2:
		msg.iface = val
	case 3:
		msg.member = val
	case 6:
		msg.dest = val
	}
}

func dispatchKeyringCall(msg dbusMsg, serial uint32, backend KeyringBackend) []byte {
	if msg.dest == "org.freedesktop.DBus" || msg.iface == "org.freedesktop.DBus" {
		return handleDBusBusCall(msg, serial)
	}
	if msg.dest != "" && msg.dest != "org.freedesktop.secrets" {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "only org.freedesktop.secrets is allowed")
	}
	switch msg.iface {
	case "org.freedesktop.DBus.Properties":
		return handleSecretProperties(msg, serial)
	case "org.freedesktop.Secret.Service":
		return handleSecretService(msg, serial)
	case "org.freedesktop.Secret.Collection":
		return handleSecretCollection(msg, serial, backend)
	case "org.freedesktop.Secret.Item":
		return handleSecretItem(msg, serial, backend)
	case "org.freedesktop.Secret.Session":
		if msg.member == "Close" {
			return dbusReply(msg.serial, serial, "", nil)
		}
	}
	return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "method refused by k2so keyring proxy")
}

func handleDBusBusCall(msg dbusMsg, serial uint32) []byte {
	switch msg.member {
	case "Hello":
		var w dbusWriter
		w.str(":1.1")
		return dbusReply(msg.serial, serial, "s", w.buf)
	case "AddMatch", "RemoveMatch":
		return dbusReply(msg.serial, serial, "", nil)
	case "GetNameOwner":
		var w dbusWriter
		w.str(":1.0")
		return dbusReply(msg.serial, serial, "s", w.buf)
	case "NameHasOwner":
		var w dbusWriter
		w.u32(1)
		return dbusReply(msg.serial, serial, "b", w.buf)
	default:
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "bus method refused")
	}
}

func handleSecretProperties(msg dbusMsg, serial uint32) []byte {
	if msg.member != "Get" {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "property operation refused")
	}
	dr := &dbusReader{buf: msg.body}
	iface, ok1 := dr.str()
	prop, ok2 := dr.str()
	if !ok1 || !ok2 {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.InvalidArgs", "bad property request")
	}
	var w dbusWriter
	switch {
	case iface == "org.freedesktop.Secret.Service" && prop == "Collections":
		w.sig("ao")
		w.stringArray([]string{secretCollectionPath})
		return dbusReply(msg.serial, serial, "v", w.buf)
	case prop == "Locked":
		w.sig("b")
		w.u32(0)
		return dbusReply(msg.serial, serial, "v", w.buf)
	case prop == "Label":
		w.sig("s")
		w.str("Login")
		return dbusReply(msg.serial, serial, "v", w.buf)
	default:
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.InvalidArgs", "unsupported property")
	}
}

func handleSecretService(msg dbusMsg, serial uint32) []byte {
	switch msg.member {
	case "OpenSession":
		dr := &dbusReader{buf: msg.body}
		alg, ok := dr.str()
		if !ok || alg != "plain" {
			return dbusError(msg.serial, serial, "org.freedesktop.Secret.Error.NotSupported", "only plain session supported")
		}
		var w dbusWriter
		w.sig("s")
		w.str("")
		w.str(secretSessionPath)
		return dbusReply(msg.serial, serial, "vo", w.buf)
	case "ReadAlias":
		var w dbusWriter
		w.str(secretCollectionPath)
		return dbusReply(msg.serial, serial, "o", w.buf)
	case "Unlock":
		dr := &dbusReader{buf: msg.body}
		paths, ok := dr.stringArray()
		if !ok {
			paths = []string{secretCollectionPath}
		}
		var w dbusWriter
		w.stringArray(paths)
		w.str("/")
		return dbusReply(msg.serial, serial, "aoo", w.buf)
	default:
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "service method refused")
	}
}

func handleSecretCollection(msg dbusMsg, serial uint32, backend KeyringBackend) []byte {
	switch msg.member {
	case "SearchItems":
		dr := &dbusReader{buf: msg.body}
		attrs, ok := dr.stringMap()
		if !ok {
			return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.InvalidArgs", "invalid attributes")
		}
		if !allowedKeyringAttrs(attrs) {
			return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "keyring item outside agy scope")
		}
		_, found, err := backend.Get(agyKeyringService, agyKeyringUser)
		if err != nil {
			return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.Failed", err.Error())
		}
		var items []string
		if found {
			items = []string{secretItemPath}
		}
		var w dbusWriter
		w.stringArray(items)
		return dbusReply(msg.serial, serial, "ao", w.buf)
	case "CreateItem":
		return handleSecretCreateItem(msg, serial, backend)
	default:
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "collection method refused")
	}
}

func handleSecretCreateItem(msg dbusMsg, serial uint32, backend KeyringBackend) []byte {
	dr := &dbusReader{buf: msg.body}
	attrs, ok := dr.itemPropsAttributes()
	if !ok {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.InvalidArgs", "invalid create properties")
	}
	if !allowedKeyringAttrs(attrs) {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "keyring item outside agy scope")
	}
	secret, ok := dr.secretValue()
	if !ok {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.InvalidArgs", "invalid secret struct")
	}
	if err := backend.Set(agyKeyringService, agyKeyringUser, secret); err != nil {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.Failed", err.Error())
	}
	var w dbusWriter
	w.str(secretItemPath)
	w.str("/")
	return dbusReply(msg.serial, serial, "oo", w.buf)
}

func handleSecretItem(msg dbusMsg, serial uint32, backend KeyringBackend) []byte {
	if msg.member != "GetSecret" || msg.path != secretItemPath {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.AccessDenied", "item method refused")
	}
	dr := &dbusReader{buf: msg.body}
	session, ok := dr.str()
	if !ok {
		session = secretSessionPath
	}
	secret, found, err := backend.Get(agyKeyringService, agyKeyringUser)
	if err != nil {
		return dbusError(msg.serial, serial, "org.freedesktop.DBus.Error.Failed", err.Error())
	}
	if !found {
		return dbusError(msg.serial, serial, "org.freedesktop.Secret.Error.NoSuchObject", "item not found")
	}
	var w dbusWriter
	w.str(session)
	w.byteArray(nil)
	w.byteArray(secret)
	w.str("text/plain")
	return dbusReply(msg.serial, serial, "(oayays)", w.buf)
}

func allowedKeyringAttrs(attrs map[string]string) bool {
	return len(attrs) == 2 && attrs["service"] == agyKeyringService && attrs["username"] == agyKeyringUser
}

func dbusReply(replySerial, serial uint32, sig string, body []byte) []byte {
	var fields dbusWriter
	fields.headerU32(5, replySerial)
	fields.headerStr(6, ":1.1")
	if sig != "" {
		fields.headerSig(8, sig)
	}
	return encodeDBusFrame(2, serial, fields.buf, body)
}

func dbusError(replySerial, serial uint32, name, text string) []byte {
	var fields dbusWriter
	fields.headerStr(4, name)
	fields.headerU32(5, replySerial)
	fields.headerStr(6, ":1.1")
	fields.headerSig(8, "s")
	var body dbusWriter
	body.str(text)
	return encodeDBusFrame(3, serial, fields.buf, body.buf)
}

func encodeDBusFrame(msgType uint8, serial uint32, fields, body []byte) []byte {
	var hdr [16]byte
	hdr[0] = 'l'
	hdr[1] = msgType
	hdr[3] = 1
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(len(body)))
	binary.LittleEndian.PutUint32(hdr[8:12], serial)
	binary.LittleEndian.PutUint32(hdr[12:16], uint32(len(fields)))
	pad := padLen(16+len(fields), 8)
	out := make([]byte, 0, 16+len(fields)+pad+len(body))
	out = append(out, hdr[:]...)
	out = append(out, fields...)
	out = append(out, make([]byte, pad)...)
	out = append(out, body...)
	return out
}

func padLen(n, align int) int {
	if rem := n % align; rem != 0 {
		return align - rem
	}
	return 0
}

type dbusWriter struct {
	buf []byte
}

func (w *dbusWriter) align(a int) {
	if p := padLen(len(w.buf), a); p > 0 {
		w.buf = append(w.buf, make([]byte, p)...)
	}
}

func (w *dbusWriter) u32(v uint32) {
	w.align(4)
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	w.buf = append(w.buf, b[:]...)
}

func (w *dbusWriter) str(s string) {
	w.u32(uint32(len(s)))
	w.buf = append(w.buf, s...)
	w.buf = append(w.buf, 0)
}

func (w *dbusWriter) sig(s string) {
	w.buf = append(w.buf, byte(len(s)))
	w.buf = append(w.buf, s...)
	w.buf = append(w.buf, 0)
}

func (w *dbusWriter) byteArray(b []byte) {
	w.u32(uint32(len(b)))
	w.buf = append(w.buf, b...)
}

func (w *dbusWriter) stringArray(items []string) {
	var sub dbusWriter
	for _, s := range items {
		sub.str(s)
	}
	w.u32(uint32(len(sub.buf)))
	w.align(4)
	w.buf = append(w.buf, sub.buf...)
}

func (w *dbusWriter) headerU32(code uint8, v uint32) {
	w.align(8)
	w.buf = append(w.buf, code)
	w.sig("u")
	w.u32(v)
}

func (w *dbusWriter) headerStr(code uint8, s string) {
	w.align(8)
	w.buf = append(w.buf, code)
	w.sig("s")
	w.str(s)
}

func (w *dbusWriter) headerSig(code uint8, s string) {
	w.align(8)
	w.buf = append(w.buf, code)
	w.sig("g")
	w.sig(s)
}

type dbusReader struct {
	buf []byte
	pos int
}

func (r *dbusReader) align(a int) {
	r.pos += padLen(r.pos, a)
}

func (r *dbusReader) byte() (uint8, bool) {
	if r.pos >= len(r.buf) {
		return 0, false
	}
	v := r.buf[r.pos]
	r.pos++
	return v, true
}

func (r *dbusReader) u32() (uint32, bool) {
	r.align(4)
	if r.pos+4 > len(r.buf) {
		return 0, false
	}
	v := binary.LittleEndian.Uint32(r.buf[r.pos : r.pos+4])
	r.pos += 4
	return v, true
}

func (r *dbusReader) str() (string, bool) {
	n, ok := r.u32()
	if !ok || r.pos+int(n)+1 > len(r.buf) {
		return "", false
	}
	s := string(r.buf[r.pos : r.pos+int(n)])
	r.pos += int(n) + 1
	return s, true
}

func (r *dbusReader) sig() (string, bool) {
	n, ok := r.byte()
	if !ok || r.pos+int(n)+1 > len(r.buf) {
		return "", false
	}
	s := string(r.buf[r.pos : r.pos+int(n)])
	r.pos += int(n) + 1
	return s, true
}

func (r *dbusReader) byteArray() ([]byte, bool) {
	n, ok := r.u32()
	if !ok || r.pos+int(n) > len(r.buf) {
		return nil, false
	}
	b := append([]byte(nil), r.buf[r.pos:r.pos+int(n)]...)
	r.pos += int(n)
	return b, true
}

func (r *dbusReader) stringArray() ([]string, bool) {
	n, ok := r.u32()
	if !ok {
		return nil, false
	}
	r.align(4)
	end := r.pos + int(n)
	if end > len(r.buf) {
		return nil, false
	}
	var out []string
	for r.pos < end {
		s, ok := r.str()
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func (r *dbusReader) stringMap() (map[string]string, bool) {
	n, ok := r.u32()
	if !ok {
		return nil, false
	}
	r.align(8)
	end := r.pos + int(n)
	if end > len(r.buf) {
		return nil, false
	}
	out := map[string]string{}
	for r.pos < end {
		r.align(8)
		k, ok1 := r.str()
		v, ok2 := r.str()
		if !ok1 || !ok2 {
			return nil, false
		}
		out[k] = v
	}
	return out, true
}

func (r *dbusReader) itemPropsAttributes() (map[string]string, bool) {
	n, ok := r.u32()
	if !ok {
		return nil, false
	}
	r.align(8)
	end := r.pos + int(n)
	if end > len(r.buf) {
		return nil, false
	}
	var attrs map[string]string
	for r.pos < end {
		r.align(8)
		key, ok1 := r.str()
		sig, ok2 := r.sig()
		if !ok1 || !ok2 {
			return nil, false
		}
		if key == "org.freedesktop.Secret.Item.Attributes" && sig == "a{ss}" {
			m, ok := r.stringMap()
			if !ok {
				return nil, false
			}
			attrs = m
			continue
		}
		if !r.skipVariantValue(sig) {
			return nil, false
		}
	}
	return attrs, true
}

func (r *dbusReader) skipVariantValue(sig string) bool {
	switch sig {
	case "s", "o":
		_, ok := r.str()
		return ok
	case "b", "u":
		_, ok := r.u32()
		return ok
	case "ay":
		_, ok := r.byteArray()
		return ok
	case "a{ss}":
		_, ok := r.stringMap()
		return ok
	default:
		return false
	}
}

func (r *dbusReader) secretValue() ([]byte, bool) {
	r.align(8)
	if _, ok := r.str(); !ok {
		return nil, false
	}
	if _, ok := r.byteArray(); !ok {
		return nil, false
	}
	val, ok := r.byteArray()
	if !ok {
		return nil, false
	}
	if _, ok := r.str(); !ok {
		return nil, false
	}
	return val, true
}
