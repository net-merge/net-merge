package tray

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"
)

// The dialog is a byte template the dialog manager reads with no room for a wrong offset: a control
// that does not start on a dword is skipped, and one whose id is the wrong width shifts every
// control after it. This checks the template that buildLimitDialog hands it, on any system.
func TestLimitDialogTemplateIsAligned(t *testing.T) {
	prompt := "Speed cap for Ethernet 3, in Mbit/s (0 for unlimited):"
	buf := buildLimitDialog(prompt)

	style := binary.LittleEndian.Uint32(buf[0:4])
	if style&dsSetFont == 0 || style&dsModalFrame == 0 || style&wsCaption == 0 {
		t.Fatalf("style %#x is missing the frame, the caption or the font", style)
	}
	if got := binary.LittleEndian.Uint16(buf[8:10]); got != 4 {
		t.Fatalf("control count = %d, want 4", got)
	}

	// menu (one zero word), class (one zero word), then the title.
	pos := 18
	pos += 2 // menu
	pos += 2 // class
	title, pos := readUTF16(buf, pos)
	if title != "net-merge" {
		t.Fatalf("title = %q", title)
	}
	if binary.LittleEndian.Uint16(buf[pos:pos+2]) != 9 {
		t.Fatalf("point size = %d, want 9", binary.LittleEndian.Uint16(buf[pos:pos+2]))
	}
	pos += 2
	face, pos := readUTF16(buf, pos)
	if face != "Segoe UI" {
		t.Fatalf("font = %q", face)
	}

	want := []struct {
		class uint16
		id    uint16
		text  string
	}{
		{classStatic, ^uint16(0), prompt},
		{classEdit, dlgEdit, ""},
		{classButton, dlgOk, "OK"},
		{classButton, dlgCancel, "Cancel"},
	}
	for i, w := range want {
		for pos%4 != 0 { // a control starts on a dword
			if buf[pos] != 0 {
				t.Fatalf("control %d: padding byte %d is %#x, want 0", i, pos, buf[pos])
			}
			pos++
		}
		if pos+22 > len(buf) {
			t.Fatalf("control %d starts at %d, past the end %d", i, pos, len(buf))
		}
		if got := binary.LittleEndian.Uint16(buf[pos+18 : pos+20]); got != 0xFFFF {
			t.Fatalf("control %d: class marker %#x, want 0xFFFF", i, got)
		}
		if got := binary.LittleEndian.Uint16(buf[pos+20 : pos+22]); got != w.class {
			t.Fatalf("control %d: class %#x, want %#x", i, got, w.class)
		}
		if got := binary.LittleEndian.Uint16(buf[pos+16 : pos+18]); got != w.id {
			t.Fatalf("control %d: id %d, want %d", i, got, w.id)
		}
		pos += 22
		text, next := readUTF16(buf, pos)
		if text != w.text {
			t.Fatalf("control %d: text %q, want %q", i, text, w.text)
		}
		pos = next
		if pos%2 != 0 {
			pos++
		}
		if binary.LittleEndian.Uint16(buf[pos:pos+2]) != 0 {
			t.Fatalf("control %d: creation data %#x, want none", i, binary.LittleEndian.Uint16(buf[pos:pos+2]))
		}
		pos += 2
	}
	if pos != len(buf) {
		t.Fatalf("read %d bytes, the template is %d", pos, len(buf))
	}
}

// A prompt with an odd number of words changes where the next control starts. It must still start
// on a dword, or that control is skipped.
func TestLimitDialogStaysAlignedForOddPrompts(t *testing.T) {
	for _, prompt := range []string{"a", "ab", "速度", "Ethernet"} {
		buf := buildLimitDialog(prompt)
		if len(buf)%2 != 0 {
			t.Errorf("prompt %q: template length %d is odd", prompt, len(buf))
		}
	}
}

// readUTF16 reads a NUL-terminated wide string that starts on a word.
func readUTF16(buf []byte, pos int) (string, int) {
	var chars []uint16
	for pos+1 < len(buf) {
		c := binary.LittleEndian.Uint16(buf[pos : pos+2])
		pos += 2
		if c == 0 {
			break
		}
		chars = append(chars, c)
	}
	return string(utf16.Decode(chars)), pos
}
