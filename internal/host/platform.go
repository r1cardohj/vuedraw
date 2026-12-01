package host

type platformWindow interface {
	run() error
	invalidate()
}
