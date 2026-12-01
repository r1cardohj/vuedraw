module vuedraw/desktop

go 1.26.0

require github.com/r1cardohj/vuedraw/native v0.0.0

replace github.com/r1cardohj/vuedraw/native => ../native

require (
	github.com/dop251/goja v0.0.0-20261127213540-516d13cfa287
	golang.org/x/image v0.45.0
)

require (
	github.com/dlclark/regexp2/v2 v2.11.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-sourcemap/sourcemap v2.1.3+incompatible // indirect
	github.com/google/pprof v0.0.0-20230207041349-798e818bf904 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)
