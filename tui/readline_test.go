package tui

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadLine(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"enter", "hello\r", "hello"},
		{"newline", "hello\n", "hello"},
		{"crlf", "hello\r\n", "hello"},
		{"stops at first line", "one\rtwo\r", "one"},
		{"empty", "\r", ""},
		{"backspace", "helo\x7flo\r", "hello"},
		{"ctrl-h backspace", "ab\x08c\r", "ac"},
		{"backspace on empty", "\x7f\x7fok\r", "ok"},
		{"backspace utf-8", "café\x7fe\r", "cafe"},
		{"arrow keys ignored", "ab\x1b[D\x1b[Cc\r", "abc"},
		{"ss3 keys ignored", "a\x1bOAb\r", "ab"},
		{"csi with params ignored", "a\x1b[1;5Cb\r", "ab"},
		{"control chars ignored", "a\tb\x01c\r", "abc"},
		{"ctrl-d mid-line ignored", "ab\x04c\r", "abc"},
		{"emoji", "secret 🤫\r", "secret 🤫"},
	}
	for _, tt := range tests {
		// Also feed one byte at a time, so escape sequences span reads
		for _, oneByte := range []bool{false, true} {
			var r io.Reader = strings.NewReader(tt.input)
			if oneByte {
				r = iotest.OneByteReader(r)
			}
			got, err := readLine(r, io.Discard, true)
			if err != nil {
				t.Errorf("%s (oneByte=%v): unexpected error %v", tt.name, oneByte, err)
			}
			if got != tt.want {
				t.Errorf("%s (oneByte=%v): got %q, want %q", tt.name, oneByte, got, tt.want)
			}
		}
	}
}

func TestReadLineNoLengthLimit(t *testing.T) {
	long := strings.Repeat("A", 200000)
	got, err := readLine(strings.NewReader(long+"\r"), io.Discard, true)
	if err != nil || got != long {
		t.Errorf("long line: got %d chars (err %v), want %d", len(got), err, len(long))
	}
}

func TestReadLineInterrupt(t *testing.T) {
	for _, input := range []string{"abc\x03", "\x04", "\x03"} {
		if _, err := readLine(strings.NewReader(input), io.Discard, true); err != errInterrupted {
			t.Errorf("%q: expected errInterrupted, got %v", input, err)
		}
	}
}

func TestReadLineEOF(t *testing.T) {
	got, err := readLine(strings.NewReader("partial"), io.Discard, true)
	if err != io.EOF || got != "partial" {
		t.Errorf("got %q, %v; want \"partial\", EOF", got, err)
	}
}

func TestReadLineEcho(t *testing.T) {
	var out bytes.Buffer
	readLine(strings.NewReader("ab\x7fc\r"), &out, true)
	if want := "ab\b \bc\r\n"; out.String() != want {
		t.Errorf("echo: got %q, want %q", out.String(), want)
	}

	out.Reset()
	readLine(strings.NewReader("secret\x7fs\r"), &out, false)
	if want := "\r\n"; out.String() != want {
		t.Errorf("no echo: got %q, want %q", out.String(), want)
	}
}
