//go:build windows

// QUANTIXA for Windows: opens the console in its own window, and can run the
// server on this PC with Docker Desktop.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

//go:embed ui
var ui embed.FS

const (
	// Reserved names that never exist on a network. The app answers them itself.
	appOrigin  = "https://app.quantixa.invalid"
	demoOrigin = "https://demo.quantixa.invalid"
	startPath  = "/function/tasks/"

	dockerPage  = "https://docs.docker.com/desktop/setup/install/windows-install/"
	webViewPage = "https://go.microsoft.com/fwlink/p/?LinkId=2124703"
	sourcePage  = "https://github.com/psudobeast/artex"
)

// settings are kept between starts.
type settings struct {
	Open    string `json:"open"`    // what to open at the start: "", "local" or a server's address
	Address string `json:"address"` // the last server the user connected to
}

// state is what the start page shows.
type state struct {
	View    string `json:"view"` // "choose" or "work"
	Address string `json:"address"`
	Message string `json:"message"`
	Problem bool   `json:"problem"` // the message is about something that went wrong
	Confirm string `json:"confirm"` // an http address the user has to agree to
	Work    work   `json:"work"`
}

type work struct {
	Title       string   `json:"title"`
	Steps       []string `json:"steps"`
	Current     int      `json:"current"`
	Hint        string   `json:"hint"`
	Since       int64    `json:"since"`
	Log         string   `json:"log"`
	Failed      bool     `json:"failed"`
	NeedsDocker bool     `json:"needsDocker"`
}

// app's fields belong to the window's thread.
type app struct {
	dir      string
	win      *window
	engine   *engine
	demo     fs.FS
	settings settings
	state    state
	log      []string
	logFile  *os.File
	pushing  bool

	server    string    // the origin that may load in the window, "" for the start page only
	opening   bool      // the next address the window goes to is ours
	arriving  bool      // the window is on its way there
	crashedAt time.Time // when the browser or a page last ended by itself
	cancel    func()    // ends the engine's current work and waits for it, nil if there is none
	quit      bool      // close without asking
}

func main() {
	runtime.LockOSThread() // Windows ties the window to this thread
	if err := run(); err != nil {
		ask(0, "QUANTIXA could not start.\n\n"+err.Error(), windows.MB_ICONERROR)
		os.Exit(1)
	}
}

func run() error {
	if _, err := windows.CreateMutex(nil, false, utf16(`Local\QUANTIXA`)); errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		showRunning()
		return nil
	}
	if !webViewInstalled() {
		if ask(0, "QUANTIXA needs the Microsoft Edge WebView2 Runtime, which is missing on this PC.\n\nDownload it from Microsoft now? Install it, then open QUANTIXA again.", windows.MB_YESNO|windows.MB_ICONINFORMATION) == idYes {
			openInBrowser(webViewPage)
		}
		return nil
	}
	cache, err := os.UserCacheDir() // %LOCALAPPDATA%
	if err != nil {
		return err
	}
	a := &app{dir: filepath.Join(cache, "QUANTIXA"), state: state{View: "choose"}}
	serverDir := filepath.Join(a.dir, "server")
	if err := os.MkdirAll(serverDir, 0o700); err != nil {
		return err
	}
	if f, err := os.Create(filepath.Join(a.dir, "crash.log")); err == nil {
		_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	}
	if a.logFile, err = os.Create(filepath.Join(serverDir, "setup.log")); err != nil {
		return err
	}
	b, err := dist.ReadFile("dist/demo.zip")
	if err != nil {
		return err
	}
	if a.demo, err = zip.NewReader(bytes.NewReader(b), int64(len(b))); err != nil {
		return err
	}
	if b, err := os.ReadFile(filepath.Join(a.dir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &a.settings)
	}
	a.engine = &engine{
		dir: serverDir,
		onStep: func(step int, hint string) {
			a.win.do(func() { a.state.Work.Current, a.state.Work.Hint = step, hint; a.push() })
		},
		onLog: func(line string) { a.win.do(func() { a.addLog(line) }) },
	}

	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		return err
	}
	a.win, err = newWindow("QUANTIXA", []menu{
		{"&QUANTIXA", []menuItem{
			{"&Start page", a.home},
			{"&Reload\tF5", func() { a.withWeb((*webView).reload) }},
			{},
			{"S&top the server on this PC", func() { a.stopLocal(false) }},
			{"Open the server's &folder", func() { shellOpen(serverDir) }},
			{},
			{"E&xit", func() { a.win.close() }},
		}},
		{"&Help", []menuItem{{"&Licenses", a.licenses}, {"&About QUANTIXA", a.about}}},
	}, a.closing)
	if err != nil {
		return err
	}
	a.win.show()
	a.openWeb(func() {
		switch a.settings.Open {
		case "":
			a.home()
		case "local":
			a.home()
			a.startLocal()
		default:
			a.open(a.settings.Open + startPath)
		}
	})
	a.win.loop()
	return nil
}

// openWeb creates the web view and then calls first.
func (a *app) openWeb(first func()) {
	var web *webView
	web = newWebView(a.win.hwnd, filepath.Join(a.dir, "web"), webEvents{
		ready: func(err error) {
			if err != nil {
				ask(a.win.hwnd, "The web page component did not start.\n\n"+err.Error(), windows.MB_ICONERROR)
				a.quit = true
				a.win.close()
				return
			}
			a.win.web = web
			a.win.fit()
			web.focus()
			first()
		},
		allow:     a.allow,
		popup:     a.popup,
		loaded:    a.loaded,
		message:   a.message,
		file:      a.file,
		crashed:   a.crashed,
		systemKey: a.win.systemKey,
		prefixes:  []string{appOrigin + "/", demoOrigin + "/"},
	})
}

func (a *app) withWeb(f func(*webView)) {
	if a.win.web != nil {
		f(a.win.web)
	}
}

// open shows a page of a server, or of the demo.
func (a *app) open(page string) {
	a.server, a.opening = origin(page), true
	name := a.server
	switch a.server {
	case localServer:
		name = "This PC"
	case demoOrigin:
		name = "Demo: sample data"
	}
	a.win.setTitle("QUANTIXA - " + name)
	a.withWeb(func(w *webView) {
		w.offline(a.server == demoOrigin)
		_ = w.navigate(page)
	})
}

// home shows the start page.
func (a *app) home() {
	a.server, a.arriving = "", false
	a.win.setTitle("QUANTIXA")
	a.withWeb(func(w *webView) {
		w.offline(false)
		_ = w.navigate(appOrigin + "/")
	})
}

// allow decides whether the window may go to an address. Only the chosen server
// and the app's own pages open in it. Links in findings come from tested
// targets: a web link the user clicks opens in the default browser.
func (a *app) allow(address string, byUser, redirected bool) bool {
	to := origin(address)
	if to == appOrigin {
		return true
	}
	if a.opening { // the engine may spell the typed address differently
		a.server, a.opening, a.arriving = to, false, true
	}
	if to != "" && to == a.server {
		return true
	}
	// A server may send the app from http to https, but not to another host.
	if redirected && strings.HasPrefix(a.server, "http://") && strings.HasPrefix(to, "https://") && hostname(to) == hostname(a.server) {
		a.server = to
		return true
	}
	switch {
	case a.arriving && redirected:
		from := a.server
		a.win.do(func() {
			a.choose(from+" leads to another address: "+to+". If you trust it, connect to that address instead.", true)
			a.home()
		})
	case byUser:
		openInBrowser(address)
	}
	return false
}

func (a *app) popup(address string, byUser bool) {
	switch to := origin(address); {
	case to != "" && to == a.server:
		a.withWeb(func(w *webView) { _ = w.navigate(address) })
	case byUser:
		openInBrowser(address)
	}
}

func (a *app) loaded(ok bool, webErrorStatus int32) {
	if ok {
		a.arriving = false
		return
	}
	reason := connectionProblem(a.server, webErrorStatus)
	if reason == "" || a.server == "" {
		return
	}
	message := fmt.Sprintf("Could not open %s. %s", a.server, reason)
	if a.server == localServer {
		message = "The server on this PC does not answer. Choose Start."
	}
	a.choose(message, true)
	a.home()
}

func (a *app) crashed(browser bool) {
	again := time.Since(a.crashedAt) < 30*time.Second // do not try forever
	a.crashedAt = time.Now()
	if browser {
		a.win.web = nil
	}
	switch {
	case browser && again:
		ask(a.win.hwnd, "The web page component stopped twice. Restart the PC, then open QUANTIXA again.", windows.MB_ICONERROR)
		a.quit = true
		a.win.close()
	case browser:
		a.openWeb(func() {
			if a.server == "" {
				a.home()
			} else {
				a.open(a.server + startPath)
			}
		})
	case again:
		a.choose("The page stopped working twice. Connect again, or restart the PC if this keeps happening.", true)
		a.home()
	default:
		a.withWeb((*webView).reload)
	}
}

// message handles what the start page sends. Pages of a server can send too, so
// the source counts.
func (a *app) message(source, body string) {
	var m struct {
		Do, Address string
		Confirmed   bool
	}
	if origin(source) != appOrigin || json.Unmarshal([]byte(body), &m) != nil {
		return
	}
	switch m.Do {
	case "hello":
		a.push()
	case "local":
		a.startLocal()
	case "connect":
		a.connect(m.Address, m.Confirmed)
	case "demo":
		a.open(demoOrigin + startPath)
	case "docker":
		openInBrowser(dockerPage)
	case "back":
		if a.cancel != nil {
			a.cancel()
		}
		a.choose("", false)
	}
}

func (a *app) connect(typed string, confirmed bool) {
	server := normalize(typed)
	switch {
	case server == "":
		a.choose("Enter an address such as https://quantixa.example.com or http://192.168.1.20:8787", true)
	case needsWarning(server) && !confirmed:
		a.choose("", false)
		a.state.Confirm = server
		a.push()
	default:
		a.settings = settings{Open: server, Address: server}
		a.save()
		a.choose("", false)
		a.open(server + startPath)
	}
}

func (a *app) startLocal() {
	var page string
	a.do("Starting QUANTIXA", steps, func(ctx context.Context) (err error) {
		page, err = a.engine.start(ctx)
		return err
	}, func() {
		a.settings.Open = "local"
		a.save()
		a.choose("", false)
		a.open(page)
	})
}

func (a *app) stopLocal(thenClose bool) {
	if a.cancel != nil {
		return
	}
	a.home()
	a.do("Stopping QUANTIXA", []string{"Stop the server and its tests"}, a.engine.stop, func() {
		a.choose("The server on this PC is stopped. Your data is kept.", false)
		if thenClose {
			a.win.close()
		}
	})
}

// do runs f in the background, shows its progress on the start page and, if it
// succeeds, calls then.
func (a *app) do(title string, steps []string, f func(context.Context) error, then func()) {
	if a.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	a.cancel = func() {
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
		a.cancel = nil
	}
	a.log = nil
	a.state = state{View: "work", Address: a.settings.Address, Work: work{Title: title, Steps: steps, Since: time.Now().UnixMilli()}}
	a.push()
	go func() {
		err := f(ctx)
		close(done)
		a.win.do(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			a.cancel = nil
			if err == nil {
				then()
				return
			}
			var p *problem
			if !errors.As(err, &p) {
				p = &problem{text: "Something went wrong: " + err.Error()}
			}
			a.addLog(p.text)
			a.state.Message, a.state.Problem = p.text, true
			a.state.Work.Failed, a.state.Work.NeedsDocker = true, p.needsDocker
			a.push()
		})
	}()
}

func (a *app) choose(message string, problem bool) {
	a.state = state{View: "choose", Address: a.settings.Address, Message: message, Problem: problem}
	a.push()
}

// push sends the state to the start page, if that is what the window shows.
func (a *app) push() {
	a.withWeb(func(w *webView) {
		if origin(w.source()) != appOrigin {
			return
		}
		a.state.Work.Log = strings.Join(a.log, "\n")
		if b, err := json.Marshal(a.state); err == nil {
			w.post(string(b))
		}
	})
}

func (a *app) addLog(line string) {
	fmt.Fprintln(a.logFile, time.Now().Format("15:04:05"), line)
	a.log = append(a.log, line)
	if len(a.log) > 300 {
		a.log = a.log[len(a.log)-300:]
	}
	if !a.pushing { // a build prints hundreds of lines a second
		a.pushing = true
		time.AfterFunc(300*time.Millisecond, func() {
			a.win.do(func() { a.pushing = false; a.push() })
		})
	}
}

func (a *app) save() {
	if b, err := json.Marshal(a.settings); err == nil {
		_ = os.WriteFile(filepath.Join(a.dir, "settings.json"), b, 0o600)
	}
}

// closing decides whether the window may close.
func (a *app) closing() bool {
	switch {
	case a.quit:
	case a.cancel != nil:
		if ask(a.win.hwnd, "QUANTIXA is still working on the server. Close anyway?\n\nParts that are finished are kept.", windows.MB_YESNO|windows.MB_ICONQUESTION) != idYes {
			return false
		}
		if a.cancel != nil {
			a.cancel()
		}
	case a.engine.started:
		switch ask(a.win.hwnd, "The server on this PC keeps running after you close this window, and its tests continue.\n\nStop the server now?", windows.MB_YESNOCANCEL|windows.MB_ICONQUESTION) {
		case idYes:
			a.stopLocal(true)
			return false
		case idNo:
		default:
			return false
		}
	}
	return true
}

func (a *app) about() {
	ask(a.win.hwnd, "QUANTIXA "+version+"\n\nA modified version of ARTEX, copyright of the ARTEX authors and contributors.\nLicensed under the GNU Affero General Public License v3.0, without any warranty.\n\nSource code: "+sourcePage, windows.MB_ICONINFORMATION)
}

// licenses opens the license texts in the default text editor.
func (a *app) licenses() {
	name := filepath.Join(a.dir, "licenses.txt")
	if b, err := dist.ReadFile("dist/licenses.txt"); err == nil && os.WriteFile(name, b, 0o600) == nil {
		shellOpen(name)
	}
}

// file answers the app's own addresses from memory.
func (a *app) file(address string) (status int, headers string, body []byte) {
	name := siteFile(address)
	var b []byte
	err := fs.ErrNotExist
	headers = "Content-Type: " + contentType(name)
	switch origin(address) {
	case appOrigin:
		headers += "\r\nContent-Security-Policy: default-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
		if name == "logo.svg" {
			b, err = fs.ReadFile(a.demo, name)
		} else {
			b, err = ui.ReadFile("ui/" + name)
		}
	case demoOrigin:
		b, err = fs.ReadFile(a.demo, name)
	}
	if err != nil {
		return 404, "Content-Type: text/plain", nil
	}
	return 200, headers, b
}

func contentType(name string) string {
	switch path.Ext(name) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".json", ".map":
		return "application/json"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	}
	return "application/octet-stream"
}
