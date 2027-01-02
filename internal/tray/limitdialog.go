package tray

import "unicode/utf16"

// The dialog Custom... shows is a classic dialog template, the one Windows has drawn since
// Windows 95. It is built here, with no Windows calls, so the layout can be checked on any system:
// the dialog manager reads these bytes with no room for a wrong offset.

const (
	dlgOk     = 1
	dlgCancel = 2
	dlgEdit   = 100

	wsVisible     = 0x10000000
	wsChild       = 0x40000000
	wsBorder      = 0x00800000
	wsTabStop     = 0x00010000
	dlgPopup      = 0x80000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	dsSetFont     = 0x40
	dsCenter      = 0x0800
	dsModalFrame  = 0x80
	dsForeground  = 0x0200
	wsExTopmost   = 0x0008
	ssNoPrefix    = 0x0080 // "&" in an adapter name is a letter, not a shortcut
	esAutoHScroll = 0x0080
	bsDefPushBtn  = 0x0001
	bsPushButton  = 0x0000

	classButton = 0x0080
	classEdit   = 0x0081
	classStatic = 0x0082
)

// buildLimitDialog lays the dialog out in dialog units: the question (with room
// for a refusal above it), the text box under it, and
// OK / Cancel at the bottom right.
func buildLimitDialog(prompt string) []byte {
	const (
		width  = 230
		height = 104
	)
	b := &dlgBuilder{}
	b.u32(dsModalFrame | dsForeground | dsCenter | dsSetFont | dlgPopup | wsCaption | wsSysMenu)
	b.u32(wsExTopmost)
	b.u16(4) // question, text box, OK, Cancel
	b.u16(0) // x
	b.u16(0) // y
	b.u16(width)
	b.u16(height)
	b.u16(0) // no menu
	b.u16(0) // the predefined dialog class
	b.str("net-merge")
	b.u16(9) // point size
	b.str("Segoe UI")

	b.item(8, 8, width-16, 42, ^uint16(0), classStatic, ssNoPrefix|wsVisible|wsChild, prompt)
	b.item(8, 54, width-16, 14, dlgEdit, classEdit, wsVisible|wsChild|wsBorder|wsTabStop|esAutoHScroll, "")
	b.item(width-116, 78, 50, 16, dlgOk, classButton, wsVisible|wsChild|wsTabStop|bsDefPushBtn, "OK")
	b.item(width-60, 78, 50, 16, dlgCancel, classButton, wsVisible|wsChild|wsTabStop|bsPushButton, "Cancel")
	return b.buf
}

// dlgBuilder appends a dialog template. Numbers are little-endian. The dialog header and every
// control start on a dword, and every string starts on a word, which is what the dialog manager
// requires; a control off that boundary is not created.
type dlgBuilder struct {
	buf []byte
}

func (b *dlgBuilder) u16(v uint16) {
	b.align(2)
	b.buf = append(b.buf, byte(v), byte(v>>8))
}

func (b *dlgBuilder) u32(v uint32) {
	b.align(4)
	b.buf = append(b.buf, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}

func (b *dlgBuilder) align(n int) {
	for len(b.buf)%n != 0 {
		b.buf = append(b.buf, 0)
	}
}

// str writes a wide string, including its terminating NUL.
func (b *dlgBuilder) str(s string) {
	b.align(2)
	for _, r := range utf16.Encode([]rune(s)) {
		b.buf = append(b.buf, byte(r), byte(r>>8))
	}
	b.buf = append(b.buf, 0, 0)
}

// atom writes a predefined window class: 0xFFFF followed by its number.
func (b *dlgBuilder) atom(class uint16) {
	b.align(2)
	b.u16(0xFFFF)
	b.u16(class)
}

// item writes one control. The documented order is style, then the extended style, and the id is
// one word. Writing the id as two words would shift the class and the dialog would not appear.
func (b *dlgBuilder) item(x, y, w, h int, id, class uint16, style uint32, title string) {
	b.align(4)
	b.u32(style)
	b.u32(0) // extended style
	b.u16(uint16(x))
	b.u16(uint16(y))
	b.u16(uint16(w))
	b.u16(uint16(h))
	b.u16(id)
	b.atom(class)
	b.str(title)
	b.align(2)
	b.u16(0) // creation data: a leading zero word means there is none
}
