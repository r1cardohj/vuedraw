package host

// jsCallable is a JavaScript function held by the host (desktop handlers,
// timers, rAF). Arguments are converted by the active engine adapter.
type jsCallable func(args ...any) error

func callJS(fn jsCallable, args ...any) error {
	if fn == nil {
		return nil
	}
	return fn(args...)
}
