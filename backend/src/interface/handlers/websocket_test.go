package handlers

import (
	"bytes"
	"testing"
)

func TestWebsocketAcceptKeyMatchesRFC6455Example(t *testing.T) {
	got := websocketAcceptKey("dGhlIHNhbXBsZSBub25jZQ==")
	want := "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
	if got != want {
		t.Fatalf("accept key = %q, want %q", got, want)
	}
}

func TestWriteFrameEncodesText(t *testing.T) {
	var buf bytes.Buffer
	if err := writeFrame(&buf, 0x1, []byte("hi")); err != nil {
		t.Fatal(err)
	}
	want := []byte{0x81, 0x02, 'h', 'i'}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("frame = % x, want % x", buf.Bytes(), want)
	}
}
