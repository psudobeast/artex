//go:build windows

package main

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassEx     = user32.NewProc("RegisterClassExW")
	procCreateWindowEx      = user32.NewProc("CreateWindowExW")
	procDefWindowProc       = user32.NewProc("DefWindowProcW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procPostMessage         = user32.NewProc("PostMessageW")
	procGetMessage          = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessage     = user32.NewProc("DispatchMessageW")
	procGetClientRect       = user32.NewProc("GetClientRect")
	procSetWindowPos        = user32.NewProc("SetWindowPos")
	procSetWindowText       = user32.NewProc("SetWindowTextW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procIsIconic            = user32.NewProc("IsIconic")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procSetFocus            = user32.NewProc("SetFocus")
	procFindWindow          = user32.NewProc("FindWindowW")
	procLoadIcon            = user32.NewProc("LoadIconW")
	procLoadCursor          = user32.NewProc("LoadCursorW")
	procGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	procSystemParamsInfo    = user32.NewProc("SystemParametersInfoW")
	procCreateMenu          = user32.NewProc("CreateMenu")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenu          = user32.NewProc("AppendMenuW")
	procGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	procSHCreateMemStream   = windows.NewLazySystemDLL("shlwapi.dll").NewProc("SHCreateMemStream")
)

const (
	wmDestroy       = 0x0002
	wmMove          = 0x0003
	wmSize          = 0x0005
	wmSetFocus      = 0x0007
	wmClose         = 0x0010
	wmCommand       = 0x0111
	wmEnterMenuLoop = 0x0211
	wmExitMenuLoop  = 0x0212
	wmDpiChanged    = 0x02E0
	wmApp           = 0x8000

	idYes = 6
	idNo  = 7

	windowClass = "QuantixaWindow"
)

type wndClassEx struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type menuItem struct {
	text string // "" draws a line
	run  func()
}

type menu struct {
	title string
	items []menuItem
}

// window is the app's only window. Its methods run on the window's thread,
// except do.
type window struct {
	hwnd     uintptr
	web      *webView // nil until it is ready
	closing  func() bool
	commands []func()
	menuKeys string // the letters that open a menu together with Alt
	inMenu   bool   // a menu is open and needs the keyboard

	mu    sync.Mutex
	queue []func()
}

func utf16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s) // only fails on a NUL character
	return p
}

func newWindow(title string, menus []menu, closing func() bool) (*window, error) {
	w := &window{closing: closing}
	instance, _, _ := procGetModuleHandle.Call(0)
	icon, _, _ := procLoadIcon.Call(instance, 1)
	cursor, _, _ := procLoadCursor.Call(0, 32512) // IDC_ARROW
	class := wndClassEx{
		wndProc: syscall.NewCallback(w.proc), instance: instance, icon: icon, iconSm: icon,
		cursor: cursor, background: 6, className: utf16(windowClass), // COLOR_WINDOW+1
	}
	class.size = uint32(unsafe.Sizeof(class))
	if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class))); r == 0 {
		return nil, err
	}

	bar, _, _ := procCreateMenu.Call()
	for _, m := range menus {
		popup, _, _ := procCreatePopupMenu.Call()
		for _, item := range m.items {
			if item.text == "" {
				procAppendMenu.Call(popup, 0x800, 0, 0) // MF_SEPARATOR
				continue
			}
			w.commands = append(w.commands, item.run)
			procAppendMenu.Call(popup, 0, uintptr(len(w.commands)), uintptr(unsafe.Pointer(utf16(item.text))))
		}
		procAppendMenu.Call(bar, 0x10, popup, uintptr(unsafe.Pointer(utf16(m.title)))) // MF_POPUP
		w.menuKeys += m.title[1:2]                                                     // titles start with & and the letter
	}

	dpi, _, _ := procGetDpiForSystem.Call()
	if dpi == 0 {
		dpi = 96
	}
	var free windows.Rect                                                 // the screen without the taskbar
	procSystemParamsInfo.Call(0x30, 0, uintptr(unsafe.Pointer(&free)), 0) // SPI_GETWORKAREA
	width := min(1280*int32(dpi)/96, free.Right-free.Left)
	height := min(860*int32(dpi)/96, free.Bottom-free.Top)
	x, y := (free.Left+free.Right-width)/2, (free.Top+free.Bottom-height)/2
	const overlappedClip = 0x02CF0000
	hwnd, _, err := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(windowClass))), uintptr(unsafe.Pointer(utf16(title))),
		overlappedClip, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, bar, instance, 0)
	if hwnd == 0 {
		return nil, err
	}
	w.hwnd = hwnd
	return w, nil
}

func (w *window) proc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmApp:
		w.mu.Lock()
		queue := w.queue
		w.queue = nil
		w.mu.Unlock()
		for _, f := range queue {
			f()
		}
		return 0
	case wmCommand:
		if id := int(wparam & 0xffff); id >= 1 && id <= len(w.commands) {
			w.commands[id-1]()
		}
		return 0
	case wmSize:
		w.fit()
	case wmMove:
		if w.web != nil {
			w.web.moved()
		}
	case wmEnterMenuLoop: // the page belongs to another process, so its keys would not reach the menu
		w.inMenu = true
		procSetFocus.Call(hwnd)
	case wmExitMenuLoop:
		w.inMenu = false
		if w.web != nil {
			w.web.focus()
		}
	case wmSetFocus:
		if w.web != nil && !w.inMenu {
			w.web.focus()
			return 0
		}
	case wmDpiChanged: // moved to a screen with another scale
		r := (*windows.Rect)(ptr(lparam))
		procSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14) // no z-order, no activation
		return 0
	case wmClose:
		if !w.closing() {
			return 0
		}
		if w.web != nil {
			w.web.close()
			w.web = nil
		}
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func (w *window) fit() {
	if minimized, _, _ := procIsIconic.Call(w.hwnd); w.web == nil || minimized != 0 {
		return
	}
	var r windows.Rect
	procGetClientRect.Call(w.hwnd, uintptr(unsafe.Pointer(&r)))
	w.web.resize(r)
}

// do runs f on the window's thread. Any goroutine may call it.
func (w *window) do(f func()) {
	w.mu.Lock()
	w.queue = append(w.queue, f)
	w.mu.Unlock()
	procPostMessage.Call(w.hwnd, wmApp, 0, 0)
}

// systemKey handles F10, or a key together with Alt, that was pressed in the web page.
func (w *window) systemKey(key uintptr) (used bool) {
	const f4, f10, wmSysCommand, scKeyMenu = 0x73, 0x79, 0x0112, 0xF100
	switch {
	case key == f4:
		w.close()
	case key == f10:
		procPostMessage.Call(w.hwnd, wmSysCommand, scKeyMenu, 0)
	case strings.ContainsRune(w.menuKeys, rune(key)):
		procPostMessage.Call(w.hwnd, wmSysCommand, scKeyMenu, key)
	default:
		return false
	}
	return true
}

func (w *window) show() { procShowWindow.Call(w.hwnd, windows.SW_SHOWDEFAULT) }
func (w *window) setTitle(s string) {
	procSetWindowText.Call(w.hwnd, uintptr(unsafe.Pointer(utf16(s))))
}
func (w *window) close() { procPostMessage.Call(w.hwnd, wmClose, 0, 0) }

// loop handles the window's messages until it is closed.
func (w *window) loop() {
	var msg struct {
		hwnd           uintptr
		message        uint32
		wparam, lparam uintptr
		time           uint32
		x, y           int32
		private        uint32
	}
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// ask shows a message box and returns the button the user chose.
func ask(owner uintptr, text string, style uint32) int32 {
	r, _ := windows.MessageBox(windows.HWND(owner), utf16(text), utf16("QUANTIXA"), style)
	return r
}
