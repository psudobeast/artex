//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// A thin binding for the few parts of Microsoft's WebView2 this app needs. The
// numbers are the positions of the methods in the interfaces of WebView2.h.

type comObject struct{ vtbl *[64]uintptr }

//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(hr) < 0 {
		return fmt.Errorf("WebView2 method %d failed: 0x%08x", method, uint32(hr))
	}
	return nil
}

func (o *comObject) object(method int) (*comObject, error) {
	var out *comObject
	if err := o.call(method, uintptr(unsafe.Pointer(&out))); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, fmt.Errorf("WebView2 method %d returned nothing", method)
	}
	return out, nil
}

func (o *comObject) queryInterface(iid string) (*comObject, error) {
	id, err := windows.GUIDFromString(iid)
	if err != nil {
		return nil, err
	}
	var out *comObject
	err = o.call(0, uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&out)))
	return out, err
}

func (o *comObject) addRef()  { syscall.SyscallN(o.vtbl[1], uintptr(unsafe.Pointer(o))) }
func (o *comObject) release() { syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o))) }

func (o *comObject) str(method int) string {
	var p *uint16
	if o.call(method, uintptr(unsafe.Pointer(&p))) != nil || p == nil {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(p))
	return windows.UTF16PtrToString(p)
}

func (o *comObject) number(method int) int32 {
	var v int32
	_ = o.call(method, uintptr(unsafe.Pointer(&v)))
	return v
}

func (o *comObject) callStr(method int, s string) error {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return err
	}
	return o.call(method, uintptr(unsafe.Pointer(p)))
}

// comHandler is an object WebView2 calls back. Its layout is a COM object: the
// vtable pointer comes first.
type comHandler struct {
	vtbl *[4]uintptr
	iid  windows.GUID
	fn   func(first uintptr, second *comObject)
}

const eNoInterface = 0x80004002

var (
	iidUnknown  = windows.GUID{Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	handlerPins runtime.Pinner // WebView2 keeps these pointers until the app ends
	handlerVtbl = &[4]uintptr{
		syscall.NewCallback(func(h *comHandler, iid *windows.GUID, out **comHandler) uintptr {
			if *iid == iidUnknown || *iid == h.iid {
				*out = h
				return 0
			}
			*out = nil
			return eNoInterface
		}),
		syscall.NewCallback(func(*comHandler) uintptr { return 1 }),
		syscall.NewCallback(func(*comHandler) uintptr { return 1 }),
		syscall.NewCallback(func(h *comHandler, first uintptr, second *comObject) uintptr {
			h.fn(first, second)
			return 0
		}),
	}
)

func newHandler(iid string, fn func(first uintptr, second *comObject)) uintptr {
	g, err := windows.GUIDFromString(iid)
	if err != nil {
		panic(err)
	}
	h := &comHandler{vtbl: handlerVtbl, iid: g, fn: fn}
	handlerPins.Pin(h)
	return uintptr(unsafe.Pointer(h))
}

// webEvents are the callbacks of a webView. All of them run on the window's thread.
type webEvents struct {
	ready     func(error)
	allow     func(url string, byUser, redirected bool) bool // may the main page go there?
	popup     func(url string, byUser bool)                  // a page asked for a new window
	loaded    func(ok bool, webErrorStatus int32)            // a page of the server, or the reason why there is none
	message   func(source, json string)
	file      func(url string) (status int, headers string, body []byte)
	crashed   func(browser bool) // the browser itself, or only the page
	systemKey func(key uintptr) (used bool)
	prefixes  []string // addresses that file() answers instead of the network
}

type webView struct {
	env, controller, view *comObject
	events                webEvents
	isOffline             bool
}

type envHandler func(hr webviewloader.HRESULT, env *comObject)

func (f envHandler) EnvironmentCompleted(hr webviewloader.HRESULT, env *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	f(hr, (*comObject)(unsafe.Pointer(env)))
	return 0
}

// webViewInstalled reports whether Windows has the WebView2 runtime.
func webViewInstalled() bool {
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	return err == nil && v != ""
}

// newWebView fills the window hwnd with a web view and calls ev.ready when it is usable.
func newWebView(hwnd uintptr, dataDir string, ev webEvents) *webView {
	w := &webView{events: ev}
	err := webviewloader.CreateCoreWebView2EnvironmentWithOptions(envHandler(func(hr webviewloader.HRESULT, env *comObject) {
		if env == nil {
			ev.ready(fmt.Errorf("WebView2 did not start (0x%08x)", uint32(hr)))
			return
		}
		env.addRef()
		w.env = env
		created := newHandler("{6c4819f3-c9b7-4260-8127-c9f5bde7f68c}", func(hr uintptr, controller *comObject) {
			if controller == nil {
				ev.ready(fmt.Errorf("WebView2 did not open (0x%08x)", uint32(hr)))
				return
			}
			controller.addRef()
			w.controller = controller
			ev.ready(w.init())
		})
		if err := env.call(3, hwnd, created); err != nil { // CreateCoreWebView2Controller
			ev.ready(err)
		}
	}), webviewloader.WithUserDataFolder(dataDir))
	if err != nil {
		ev.ready(err)
	}
	return w
}

func (w *webView) init() error {
	view, err := w.controller.object(25) // get_CoreWebView2
	if err != nil {
		return err
	}
	w.view = view
	settings, err := view.object(3)
	if err != nil {
		return err
	}
	defer settings.release()
	if err := settings.call(16, 0); err != nil { // put_AreHostObjectsAllowed
		return err
	}
	// Do not remember what is typed into forms: it can hold passwords and targets.
	s4, err := settings.queryInterface("{cb56846c-4168-4d53-b04f-03b6d6796ff2}")
	if err != nil {
		return err
	}
	defer s4.release()
	if err := errors.Join(s4.call(26, 0), s4.call(28, 0)); err != nil { // put_IsPasswordAutosaveEnabled, put_IsGeneralAutofillEnabled
		return err
	}

	// Do not send the console's addresses and files to Microsoft for a reputation check.
	// Runtimes older than 2023 cannot turn it off.
	if s8, err := settings.queryInterface("{9e6b0e8f-86ad-4e81-8147-a9b5edb68650}"); err == nil {
		defer s8.release()
		if err := s8.call(36, 0); err != nil { // put_IsReputationCheckingRequired
			return err
		}
	}

	addTo := func(o *comObject, method int, iid string, fn func(args *comObject)) {
		var token int64
		h := newHandler(iid, func(_ uintptr, args *comObject) { fn(args) })
		err = errors.Join(err, o.call(method, h, uintptr(unsafe.Pointer(&token))))
	}
	add := func(method int, iid string, fn func(args *comObject)) { addTo(view, method, iid, fn) }
	add(7, "{9adbe429-f36d-432b-9ddc-f8881fbd76e3}", func(a *comObject) { // NavigationStarting
		if !w.events.allow(a.str(3), a.number(4) != 0, a.number(5) != 0) {
			_ = a.call(8, 1) // put_Cancel
		}
	})
	add(15, "{d33a35bf-1c49-4f98-93ab-006e0533fe1c}", func(a *comObject) { // NavigationCompleted
		ok := a.number(3) != 0
		if a2, err := a.queryInterface("{fdf8b738-ee1e-4db2-a329-8d7d7b74d792}"); err == nil {
			if status := a2.number(6); status != 0 && status/100 != 3 { // get_HttpStatusCode
				ok = true // the server sent a page, if only about an error
			}
			a2.release()
		}
		w.events.loaded(ok, a.number(4))
	})
	add(44, "{d4c185fe-c81c-4989-97af-2d3fa7ab5651}", func(a *comObject) { // NewWindowRequested
		_ = a.call(6, 1) // put_Handled
		w.events.popup(a.str(3), a.number(8) != 0)
	})
	add(34, "{57213f19-00e6-49fa-8e07-898ea01ecbd2}", func(a *comObject) { // WebMessageReceived
		w.events.message(a.str(3), a.str(4))
	})
	add(25, "{79e0aea4-990b-42d9-aa1d-0fcc2e5bc7f1}", func(a *comObject) { // ProcessFailed
		if kind := a.number(3); kind <= 1 { // the browser or the page ended; other parts restart themselves
			w.events.crashed(kind == 0)
		}
	})
	addTo(w.controller, 19, "{b29c7e28-fa79-41a8-8e44-65811c76dcb2}", func(a *comObject) { // AcceleratorKeyPressed
		if a.number(3) == 2 && w.events.systemKey(uintptr(a.number(4))) { // SYSTEM_KEY_DOWN
			_ = a.call(8, 1) // put_Handled
		}
	})
	add(55, "{ab00b74c-15f1-4646-80e8-e76341d25d71}", w.answer) // WebResourceRequested
	if err != nil {
		return err
	}
	for _, p := range w.events.prefixes {
		if err := w.intercept(57, p+"*"); err != nil {
			return err
		}
	}
	return nil
}

// intercept adds (57) or removes (58) a filter for the requests that file() answers.
func (w *webView) intercept(method int, pattern string) error {
	p, err := windows.UTF16PtrFromString(pattern)
	if err != nil {
		return err
	}
	return w.view.call(method, uintptr(unsafe.Pointer(p)), 0)
}

// offline sends every request to file(), so that none reaches a network.
func (w *webView) offline(on bool) {
	if on != w.isOffline {
		w.isOffline = on
		_ = w.intercept(map[bool]int{true: 57, false: 58}[on], "*")
	}
}

// answer serves a request for one of the prefixes from memory.
func (w *webView) answer(args *comObject) {
	req, err := args.object(3)
	if err != nil {
		return
	}
	url := req.str(3)
	req.release()
	status, headers, body := w.events.file(url)
	reason := "OK"
	if status != 200 {
		reason = "Not Found"
	}
	var data uintptr
	if len(body) > 0 {
		data = uintptr(unsafe.Pointer(&body[0]))
	}
	stream, _, _ := procSHCreateMemStream.Call(data, uintptr(len(body)))
	runtime.KeepAlive(body)
	if stream == 0 {
		return
	}
	defer (*comObject)(ptr(stream)).release()
	r, err1 := windows.UTF16PtrFromString(reason)
	h, err2 := windows.UTF16PtrFromString(headers + "\r\nX-Content-Type-Options: nosniff\r\nCache-Control: no-store")
	if err1 != nil || err2 != nil {
		return
	}
	var resp *comObject
	if w.env.call(4, stream, uintptr(status), uintptr(unsafe.Pointer(r)), uintptr(unsafe.Pointer(h)), uintptr(unsafe.Pointer(&resp))) != nil || resp == nil {
		return
	}
	defer resp.release()
	_ = args.call(5, uintptr(unsafe.Pointer(resp)))
}

func (w *webView) source() string            { return w.view.str(4) }
func (w *webView) navigate(url string) error { return w.view.callStr(5, url) }
func (w *webView) reload()                   { _ = w.view.call(31) }
func (w *webView) post(json string)          { _ = w.view.callStr(32, json) }
func (w *webView) focus()                    { _ = w.controller.call(12, 0) }
func (w *webView) moved()                    { _ = w.controller.call(23) }
func (w *webView) close()                    { _ = w.controller.call(24) }

func (w *webView) resize(r windows.Rect) { _ = w.controller.call(6, uintptr(unsafe.Pointer(&r))) }

// ptr turns an address that Windows returned into a pointer.
func ptr(addr uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&addr)) }
