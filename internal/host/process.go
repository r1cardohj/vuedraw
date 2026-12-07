package host

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"

	"github.com/dop251/goja"
)

// windowProcess owns the process-wide window registry. Tray and application
// menu attach to the primary window; secondary windows each get an independent
// goja runtime + Vue root (model A).
type windowProcess struct {
	mu           sync.Mutex
	primaryID    string
	primaryApp   *application
	sessions     map[string]*windowSession
	nextSeq      int
	bundleName   string
	bundleSource string
	baseConfig   Config

	// Lifecycle queue (mygo postMain): window open/close/quit always run on a
	// later UI turn via signalLifecycle, never inside the click/drain stack.
	lifeMu          sync.Mutex
	lifeQueue       []func()
	lifeClosed      bool
	signalLifecycle func()

	createNative func(app *application, primary bool) error
	closeNative  func(app *application) error
	showNative   func(app *application) error
	quitNative   func() error
}

type windowSession struct {
	id      string
	app     *application
	primary bool
	closing bool
}

type openWindowOptions struct {
	Title  string `json:"title"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Entry selects the JS bundle. Empty or "main" reuses the primary bundle
	// (independent goja + Vue mount). Other values may be an absolute .js path.
	Entry string `json:"entry"`
	URL   string `json:"url"`
}

func newWindowProcess(primary *application, bundleName, bundleSource string) *windowProcess {
	proc := &windowProcess{
		primaryID:    "primary",
		primaryApp:   primary,
		sessions:     make(map[string]*windowSession),
		nextSeq:      1,
		bundleName:   bundleName,
		bundleSource: bundleSource,
		baseConfig:   primary.config,
	}
	primary.process = proc
	primary.windowID = proc.primaryID
	proc.sessions[proc.primaryID] = &windowSession{id: proc.primaryID, app: primary, primary: true}
	return proc
}

func (app *application) shellApp() *application {
	if app == nil {
		return nil
	}
	if app.process != nil && app.process.primaryApp != nil {
		return app.process.primaryApp
	}
	return app
}

func (proc *windowProcess) openWindow(opts openWindowOptions) (string, error) {
	if proc.createNative == nil {
		return "", fmt.Errorf("native window factory unavailable")
	}
	sourceName, source, err := proc.resolveEntry(opts)
	if err != nil {
		return "", err
	}
	childConfig := proc.baseConfig
	childConfig.Secondary = true
	// Reserve identity before evaluating the bundle so secondary chrome and
	// native hooks see a real window id (mygo: native handle / id before content).
	proc.mu.Lock()
	proc.nextSeq++
	id := "window-" + strconv.Itoa(proc.nextSeq)
	proc.mu.Unlock()

	child, err := newApplicationConfigured(sourceName, source, childConfig)
	if err != nil {
		return "", err
	}
	// Apply after configureWindow from the bundle so openWindow options win.
	if opts.Title != "" {
		child.config.Title = opts.Title
	}
	if opts.Width > 0 {
		child.config.Width = opts.Width
	}
	if opts.Height > 0 {
		child.config.Height = opts.Height
	}
	child.config.Secondary = true
	child.process = proc
	child.windowID = id
	proc.mu.Lock()
	proc.sessions[id] = &windowSession{id: id, app: child, primary: false}
	proc.mu.Unlock()

	if err := proc.createNative(child, false); err != nil {
		proc.mu.Lock()
		delete(proc.sessions, id)
		proc.mu.Unlock()
		return "", err
	}
	// openWindow only runs from the lifecycle queue (already off the click
	// stack). Show in this same turn — a second postMain hop for settleShow
	// was losing wakeups under present-message pressure.
	if proc.showNative != nil {
		if err := proc.showNative(child); err != nil {
			log.Printf("show secondary window: %v", err)
			if proc.closeNative != nil {
				_ = proc.closeNative(child)
			}
			proc.removeSession(id)
			return "", err
		}
	}
	// Secondary steal of focus/GL must not leave the primary's paint and
	// hit-test out of sync — otherwise toolbar clicks show no press feedback.
	proc.refreshPrimaryInput()
	return id, nil
}

func (proc *windowProcess) resolveEntry(opts openWindowOptions) (string, string, error) {
	if opts.URL != "" {
		return "", "", fmt.Errorf("window.open url is not supported yet; use entry or omit for the primary bundle")
	}
	entry := opts.Entry
	if entry == "" || entry == "main" {
		return proc.bundleName, proc.bundleSource, nil
	}
	data, err := os.ReadFile(entry)
	if err != nil {
		return "", "", fmt.Errorf("window.open entry %q: %w", entry, err)
	}
	return entry, string(data), nil
}

func (proc *windowProcess) closeWindow(id string) error {
	if id == "" {
		return fmt.Errorf("window id required")
	}
	proc.mu.Lock()
	session, ok := proc.sessions[id]
	if !ok {
		proc.mu.Unlock()
		// Idempotent: title-bar close or a prior Close Window may have already
		// removed the session; treat as success so the demo can clear its id.
		return nil
	}
	if session.primary {
		proc.mu.Unlock()
		return proc.quit()
	}
	if session.closing {
		proc.mu.Unlock()
		return nil
	}
	session.closing = true
	proc.mu.Unlock()

	// Notify while the session is still registered (mygo keeps the window
	// visible to completion), then destroy native surface, then drop registry.
	proc.dispatchWindowClose(id)
	if proc.closeNative != nil {
		if err := proc.closeNative(session.app); err != nil {
			proc.mu.Lock()
			session.closing = false
			proc.mu.Unlock()
			return err
		}
	}
	proc.removeSession(id)
	// Return activation to the primary so the next toolbar click is not an
	// "activation-only" dead click with no press darkening.
	if proc.showNative != nil && proc.primaryApp != nil {
		if err := proc.showNative(proc.primaryApp); err != nil {
			log.Printf("refocus primary after close: %v", err)
			proc.refreshPrimaryInput()
		}
	} else {
		proc.refreshPrimaryInput()
	}
	return nil
}

// refreshPrimaryInput restores primary click hit-testing after secondary
// create/destroy (capture, button press state, and a forced present).
func (proc *windowProcess) refreshPrimaryInput() {
	if proc == nil || proc.primaryApp == nil {
		return
	}
	type inputRefresher interface {
		refreshForInput()
	}
	if host, ok := proc.primaryApp.nativeSurface.(inputRefresher); ok && host != nil {
		host.refreshForInput()
	}
}

func (proc *windowProcess) showWindow(id string) error {
	if id == "" {
		id = proc.primaryID
	}
	proc.mu.Lock()
	session, ok := proc.sessions[id]
	proc.mu.Unlock()
	if !ok {
		return fmt.Errorf("unknown window %q", id)
	}
	if proc.showNative == nil {
		return errWindowOpsUnavailable
	}
	return proc.showNative(session.app)
}

func (proc *windowProcess) quit() error {
	proc.dispatchWindowClose("")
	if proc.quitNative != nil {
		return proc.quitNative()
	}
	return errWindowOpsUnavailable
}

func (proc *windowProcess) removeSession(id string) {
	proc.mu.Lock()
	defer proc.mu.Unlock()
	delete(proc.sessions, id)
}

func (proc *windowProcess) sessionCount() int {
	proc.mu.Lock()
	defer proc.mu.Unlock()
	return len(proc.sessions)
}

func (proc *windowProcess) lookup(id string) *windowSession {
	proc.mu.Lock()
	defer proc.mu.Unlock()
	return proc.sessions[id]
}

func (proc *windowProcess) forEachSession(fn func(*windowSession)) {
	proc.mu.Lock()
	sessions := make([]*windowSession, 0, len(proc.sessions))
	for _, session := range proc.sessions {
		sessions = append(sessions, session)
	}
	proc.mu.Unlock()
	for _, session := range sessions {
		fn(session)
	}
}

func (proc *windowProcess) dispatchWindowClose(id string) {
	proc.forEachSession(func(session *windowSession) {
		session.app.dispatchWindowClose(id)
	})
}

func (app *application) dispatchWindowClose(id string) {
	if app == nil || app.js == nil {
		return
	}
	value := app.js.Get("__vuedrawWindowClose")
	if fn, ok := goja.AssertFunction(value); ok {
		argID := id
		if argID == "" {
			argID = app.windowID
		}
		if _, err := fn(goja.Undefined(), app.js.ToValue(argID)); err != nil {
			log.Printf("window close: %v", err)
		}
	}
}
