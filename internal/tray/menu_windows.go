//go:build windows && amd64

package tray

import (
	"strings"
	"sync/atomic"
	"time"
	"unsafe"

	"fyne.io/systray"
	"golang.org/x/sys/windows"

	"net-merge/internal/logx"
	"net-merge/internal/nics"
	"net-merge/internal/winmenu"
)

// On Windows there are two menus with the same items: our own, drawn like the Windows 11 desktop context
// menu, and systray's plain native one. A click on the icon opens ours, unless a screen reader or high
// contrast is on (see menu_mode.go), when it opens the native one. systray still owns the icon.
//
// menuItem is one row in both. Whatever the tray does to it is done to both, and a click on either one
// arrives on ClickedCh.
type menuItem struct {
	ClickedCh chan struct{}
	w         *winmenu.Item
	n         *systray.MenuItem
}

func newMenuItem(w *winmenu.Item, n *systray.MenuItem) *menuItem {
	it := &menuItem{ClickedCh: make(chan struct{}, 1), w: w, n: n}
	go func() {
		for {
			select {
			case <-w.ClickedCh:
			case <-n.ClickedCh:
			}
			select { // a click is dropped if one is already waiting, as in both menus
			case it.ClickedCh <- struct{}{}:
			default:
			}
		}
	}()
	return it
}

// nativeText is a title as the native menu wants it: Windows reads "&" there as a keyboard mnemonic, so
// an ISP name or an alias with one needs it doubled. The drawn menu shows text as it is.
func nativeText(s string) string { return strings.ReplaceAll(s, "&", "&&") }

func addMenuItem(title, tooltip string) *menuItem {
	return newMenuItem(winmenu.AddMenuItem(title, tooltip), systray.AddMenuItem(nativeText(title), tooltip))
}

func addMenuItemCheckbox(title, tooltip string, checked bool) *menuItem {
	return newMenuItem(winmenu.AddMenuItemCheckbox(title, tooltip, checked), systray.AddMenuItemCheckbox(nativeText(title), tooltip, checked))
}

func addSeparator() {
	winmenu.AddSeparator()
	systray.AddSeparator()
}

func (it *menuItem) AddSubMenuItemCheckbox(title, tooltip string, checked bool) *menuItem {
	return newMenuItem(it.w.AddSubMenuItemCheckbox(title, tooltip, checked), it.n.AddSubMenuItemCheckbox(nativeText(title), tooltip, checked))
}

// AddSubMenuItem adds a plain row (no check mark) to this row's submenu, in both menus.
func (it *menuItem) AddSubMenuItem(title, tooltip string) *menuItem {
	return newMenuItem(it.w.AddSubMenuItem(title, tooltip), it.n.AddSubMenuItem(nativeText(title), tooltip))
}

func (it *menuItem) SetTitle(title string) {
	it.w.SetTitle(title)
	it.n.SetTitle(nativeText(title))
}

func (it *menuItem) SetTooltip(tooltip string) { it.n.SetTooltip(tooltip) } // the drawn menu has none
func (it *menuItem) Disable()                  { it.w.Disable(); it.n.Disable() }
func (it *menuItem) Hide()                     { it.w.Hide(); it.n.Hide() }
func (it *menuItem) Show()                     { it.w.Show(); it.n.Show() }
func (it *menuItem) Check()                    { it.w.Check(); it.n.Check() }
func (it *menuItem) Uncheck()                  { it.w.Uncheck(); it.n.Uncheck() }
func (it *menuItem) Checked() bool             { return it.w.Checked() }

// plain is the plain_menu setting: the native menu always, whatever the system says. Without a click
// handler systray opens its native menu by itself, so then there is nothing to set up.
func startMenu(plain bool) {
	if plain {
		return
	}
	hwnd := systrayWindow()
	if hwnd == 0 {
		logx.Printf("warning: the tray icon's window was not found, so it opens the plain menu\n")
		return
	}
	winmenu.Start()
	clicks := &trayClicks{popup: winmenu.Popup}
	sw := &menuSwitcher{apply: clicks.native.Store}
	sw.update(systemAccessibility.needsNativeMenu())
	clicks.watch(hwnd)
	go func() {
		for range time.Tick(time.Second) {
			sw.update(systemAccessibility.needsNativeMenu())
		}
	}()
}

// trayClicks takes the clicks on the icon before systray sees them, and opens the drawn menu, unless
// native is set. systray's own SetOnTapped is a plain variable that its window thread reads, so it can't
// be switched from another goroutine while the tray runs (#145).
type trayClicks struct {
	native atomic.Bool
	popup  func()
	next   uintptr // systray's window procedure
}

const (
	systrayMessage = 0x0400 + 1 // WM_USER + 1, what systray v1.12.2 has the icon send
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
)

var (
	pGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	pGetWindowLongPtr         = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtr         = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProc           = user32.NewProc("CallWindowProcW")
)

// systrayWindow is the hidden window systray made for the icon in this process, or 0.
func systrayWindow() uintptr {
	class, _ := windows.UTF16PtrFromString("SystrayClass")
	for h := uintptr(0); ; {
		h, _, _ = pFindWindowEx.Call(0, h, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			return 0
		}
		var pid uint32
		pGetWindowThreadProcessID.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid == windows.GetCurrentProcessId() { // another program can use systray too
			return h
		}
	}
}

// watch puts handle in front of the window's own procedure.
func (c *trayClicks) watch(hwnd uintptr) {
	const gwlpWndProc = ^uintptr(3) // GWLP_WNDPROC, -4
	c.next, _, _ = pGetWindowLongPtr.Call(hwnd, gwlpWndProc)
	pSetWindowLongPtr.Call(hwnd, gwlpWndProc, windows.NewCallback(c.handle))
}

func (c *trayClicks) handle(hwnd, message, wParam, lParam uintptr) uintptr {
	if message == systrayMessage && (lParam == wmLButtonUp || lParam == wmRButtonUp) && !c.native.Load() {
		c.popup()
		return 0
	}
	r, _, _ := pCallWindowProc.Call(c.next, hwnd, message, wParam, lParam)
	return r
}

// setAdapterIcon tells the drawn menu what kind of adapter a row is, and it draws the matching Fluent
// icon. The native menu stays plain.
func setAdapterIcon(it *menuItem, kind nics.Kind) { it.w.SetAdapterKind(string(kind)) }

// menuText leaves the row as it is: each menu makes it right for itself (see nativeText), and the mark
// after an alias (see adapterRow) keeps the numbers on the same side.
func menuText(s string) string { return s }

// setSymbol names the row's icon for the drawn menu. The row's text cannot be used for that once the
// menu is not in English (see winmenu.SetSymbol); the native menu has no icons here.
func setSymbol(it *menuItem, name string) { it.w.SetSymbol(name) }

// setHeaderSymbol follows the first row's state here: merging, paused, an error, turning on.
func setHeaderSymbol(it *menuItem, name string) { it.w.SetSymbol(name) }

// systemAccessibility reads the two settings from Windows.
var systemAccessibility = accessibility{screenReader: screenReaderRunning, highContrast: highContrastOn}

var pSystemParametersInfo = user32.NewProc("SystemParametersInfoW")

const (
	spiGetHighContrast = 0x0042
	spiGetScreenReader = 0x0046
	hcfHighContrastOn  = 0x00000001
)

// highContrastInfo is HIGHCONTRASTW.
type highContrastInfo struct {
	size, flags   uint32
	defaultScheme *uint16
}

func screenReaderRunning() bool {
	var on int32
	r, _, _ := pSystemParametersInfo.Call(spiGetScreenReader, 0, uintptr(unsafe.Pointer(&on)), 0)
	return r != 0 && on != 0
}

func highContrastOn() bool {
	hc := highContrastInfo{}
	hc.size = uint32(unsafe.Sizeof(hc))
	r, _, _ := pSystemParametersInfo.Call(spiGetHighContrast, uintptr(hc.size), uintptr(unsafe.Pointer(&hc)), 0)
	return r != 0 && hc.flags&hcfHighContrastOn != 0
}
