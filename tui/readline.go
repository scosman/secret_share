package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"unicode/utf8"

	"golang.org/x/term"
)

// errInterrupted is returned by readLine on Ctrl+C, or Ctrl+D on an empty line.
var errInterrupted = errors.New("interrupted")

const (
	keyCtrlC     = 3
	keyCtrlD     = 4
	keyBackspace = 8
	keyEnter     = '\r'
	keyNewline   = '\n'
	keyEscape    = 0x1b
	keyDelete    = 127
)

// readLineRaw reads one line from the terminal in raw mode, with no length
// limit: the terminal's own line mode caps lines (1024 chars on macOS), and
// keys and encrypted secrets are longer. Typed characters are shown only if
// echo is set. Returns ok=false if raw mode is unavailable. Exits on Ctrl+C,
// or Ctrl+D on an empty line.
func readLineRaw(echo bool) (line string, ok bool) {
	oldState, err := term.MakeRaw(int(syscall.Stdin))
	if err != nil {
		return "", false
	}
	defer term.Restore(int(syscall.Stdin), oldState)

	line, err = readLine(os.Stdin, os.Stdout, echo)
	if err == errInterrupted {
		// Restore terminal state before exiting
		term.Restore(int(syscall.Stdin), oldState)
		fmt.Println()
		os.Exit(0)
	}
	return line, true
}

// readLine reads raw-mode input from r until Enter, handling backspace and
// ignoring other control keys and escape sequences (e.g. arrow keys). If echo
// is set, the line is echoed to w. A newline is always written at the end.
func readLine(r io.Reader, w io.Writer, echo bool) (string, error) {
	var line []byte
	buf := make([]byte, 4096)
	escState := 0 // 0: none, 1: after ESC, 2: in a CSI/SS3 sequence

	for {
		n, err := r.Read(buf)
		var out []byte
		for _, b := range buf[:n] {
			switch {
			case escState == 1:
				// ESC [ and ESC O start a multi-byte sequence; anything else ends it
				escState = 0
				if b == '[' || b == 'O' {
					escState = 2
				}
			case escState == 2:
				// A sequence ends with a byte in 0x40-0x7e
				if b >= 0x40 && b <= 0x7e {
					escState = 0
				}
			case b == keyEnter || b == keyNewline:
				w.Write(append(out, '\r', '\n'))
				return string(line), nil
			case b == keyCtrlC:
				w.Write(out)
				return "", errInterrupted
			case b == keyCtrlD:
				if len(line) == 0 {
					w.Write(out)
					return "", errInterrupted
				}
			case b == keyBackspace || b == keyDelete:
				if len(line) > 0 {
					_, size := utf8.DecodeLastRune(line)
					line = line[:len(line)-size]
					if echo {
						out = append(out, '\b', ' ', '\b')
					}
				}
			case b == keyEscape:
				escState = 1
			case b < 0x20:
				// Ignore other control characters
			default:
				line = append(line, b)
				if echo {
					out = append(out, b)
				}
			}
		}
		w.Write(out)
		if err != nil {
			w.Write([]byte("\r\n"))
			return string(line), err
		}
	}
}
