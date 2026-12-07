package host

// lifecycleMethods create or destroy native windows. Following mygo's
// postMain pattern, they always run on a later UI-loop turn — never inline
// inside pointer dispatch, paint, or the promise-drain that queued them.
var lifecycleMethods = map[string]struct{}{
	"window.open":  {},
	"window.close": {},
	"app.quit":     {},
}

func isLifecycleMethod(method string) bool {
	_, ok := lifecycleMethods[method]
	return ok
}

// postLifecycle schedules fn on the process UI lifecycle queue (mygo postMain).
// It always enqueues, even when already on the UI thread, so window
// create/destroy cannot re-enter the input or drain stack that requested it.
func (proc *windowProcess) postLifecycle(fn func()) bool {
	if proc == nil || fn == nil {
		return false
	}
	proc.lifeMu.Lock()
	if proc.lifeClosed {
		proc.lifeMu.Unlock()
		return false
	}
	proc.lifeQueue = append(proc.lifeQueue, fn)
	first := len(proc.lifeQueue) == 1
	proc.lifeMu.Unlock()
	// mygo mainLoop.post: signal on empty→nonempty. The process wake target
	// (hidden appHwnd / vuedrawLifecycle) coalesces further posts.
	if first && proc.signalLifecycle != nil {
		proc.signalLifecycle()
	}
	return true
}

// drainLifecycle runs queued jobs until empty (mygo mainLoop.drain). Called
// from the process-owned wake target — not from a visible window's input or
// notify WndProc. Re-signals before each job when more remain so a nested
// native pump cannot trap the rest of the queue.
func (proc *windowProcess) drainLifecycle() {
	if proc == nil {
		return
	}
	for {
		proc.lifeMu.Lock()
		if len(proc.lifeQueue) == 0 {
			proc.lifeMu.Unlock()
			return
		}
		fn := proc.lifeQueue[0]
		proc.lifeQueue[0] = nil
		proc.lifeQueue = proc.lifeQueue[1:]
		more := len(proc.lifeQueue) > 0
		proc.lifeMu.Unlock()
		if more && proc.signalLifecycle != nil {
			proc.signalLifecycle()
		}
		fn()
	}
}

func (proc *windowProcess) hasLifecycleWork() bool {
	if proc == nil {
		return false
	}
	proc.lifeMu.Lock()
	defer proc.lifeMu.Unlock()
	return len(proc.lifeQueue) > 0
}

// shutdownLifecycle rejects later posts after draining (app quit).
func (proc *windowProcess) shutdownLifecycle() {
	if proc == nil {
		return
	}
	for {
		proc.lifeMu.Lock()
		empty := len(proc.lifeQueue) == 0
		if empty {
			proc.lifeClosed = true
			proc.lifeMu.Unlock()
			return
		}
		proc.lifeMu.Unlock()
		proc.drainLifecycle()
	}
}

// queueLifecycleInvoke defers a UI-thread native invoke onto the process
// lifecycle queue and resolves its promise when that turn runs.
func (app *application) queueLifecycleInvoke(inv pendingUIInvoke) {
	proc := app.process
	if proc == nil {
		result, err := app.executeNativeMethod(inv.method, inv.payload)
		app.completeNativeResult(nativeInvokeResult{id: inv.id, result: result, err: err})
		return
	}
	owner := app
	ok := proc.postLifecycle(func() {
		result, err := owner.executeNativeMethod(inv.method, inv.payload)
		owner.completeNativeResult(nativeInvokeResult{id: inv.id, result: result, err: err})
		if err := owner.processNativeResults(); err != nil {
			// Logged by callers that care; keep the lifecycle turn alive.
			_ = err
		}
	})
	if !ok {
		app.completeNativeResult(nativeInvokeResult{id: inv.id, err: errWindowOpsUnavailable})
	}
}
