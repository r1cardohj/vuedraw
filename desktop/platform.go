package main

type platformWindow interface {
	run() error
	invalidate()
}
