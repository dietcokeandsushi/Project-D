package handlers

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// websocketKeyGUID is the fixed string from RFC 6455 section 1.3.
const websocketKeyGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// wsConn is one upgraded WebSocket connection. Writes are serialized
// because the handler writes from one goroutine, but a mutex keeps it
// safe if that ever changes.
type wsConn struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
}

// upgradeWebSocket answers the HTTP upgrade handshake (RFC 6455) and
// returns the raw connection. The client must send a valid Sec-WebSocket-Key.
func upgradeWebSocket(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return nil, errors.New("missing Sec-WebSocket-Key")
	}
	if !headerContains(r.Header.Get("Connection"), "upgrade") ||
		!headerContains(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "not a websocket upgrade", http.StatusBadRequest)
		return nil, errors.New("not a websocket upgrade")
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijack not supported", http.StatusInternalServerError)
		return nil, errors.New("hijack not supported")
	}

	accept := websocketAcceptKey(key)
	response := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"

	conn, brw, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(conn, response); err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = brw.Flush()
	return &wsConn{conn: conn, br: brw.Reader}, nil
}

func websocketAcceptKey(key string) string {
	sum := sha1.Sum([]byte(key + websocketKeyGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func headerContains(value string, needle string) bool {
	for _, part := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(part), needle) {
			return true
		}
	}
	return false
}

// WriteText sends one text frame from the server (never masked).
func (c *wsConn) WriteText(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return writeFrame(c.conn, 0x1, []byte(text))
}

// Close closes the underlying connection.
func (c *wsConn) Close() error {
	return c.conn.Close()
}

func writeFrame(w io.Writer, opcode byte, payload []byte) error {
	header := []byte{0x80 | opcode}
	length := len(payload)
	switch {
	case length < 126:
		header = append(header, byte(length))
	case length <= 0xffff:
		header = append(header, 126, byte(length>>8), byte(length))
	default:
		header = append(header, 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(length))
		header = append(header, ext[:]...)
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	if length == 0 {
		return nil
	}
	_, err := w.Write(payload)
	return err
}

var errWSClosed = errors.New("websocket closed")

// ReadFrame reads one client frame. It is kept for completeness and tests;
// the stream handler only writes, so it runs in a goroutine there if used.
func (c *wsConn) ReadFrame() (byte, []byte, error) {
	for {
		opcode, payload, err := c.readSingleFrame()
		if err != nil {
			return 0, nil, err
		}
		switch opcode {
		case 0x9: // ping -> pong
			_ = c.writePong(payload)
			continue
		case 0x8: // close
			return opcode, payload, errWSClosed
		case 0x1, 0x2, 0x0:
			return opcode, payload, nil
		default:
			return opcode, payload, fmt.Errorf("unsupported opcode %d", opcode)
		}
	}
}

func (c *wsConn) writePong(payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return writeFrame(c.conn, 0xA, payload)
}

func (c *wsConn) readSingleFrame() (byte, []byte, error) {
	var head [2]byte
	if _, err := io.ReadFull(c.br, head[:]); err != nil {
		return 0, nil, err
	}
	opcode := head[0] & 0x0f
	masked := head[1]&0x80 != 0
	length := uint64(head[1] & 0x7f)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > 1<<20 {
		return 0, nil, errors.New("frame too large")
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.br, maskKey[:]); err != nil {
			return 0, nil, err
		}
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(c.br, payload); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return opcode, payload, nil
}
