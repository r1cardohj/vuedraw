package host

import "os"

func getenvMoejsJIT() string {
	return os.Getenv("MOEJS_JIT")
}
