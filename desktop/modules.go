package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dop251/goja"
)

// moduleSystem evaluates CommonJS modules and hot-reloads changed files.
// Module identities are preserved across reloads: the same module/exports
// objects are reused, and HMR accept callbacks are invoked after re-evaluation.
type moduleSystem struct {
	dir      string
	runtime  *goja.Runtime
	registry map[string]*moduleRecord
}

type moduleRecord struct {
	module  *goja.Object
	exports *goja.Object
	modTime time.Time
	accepts []goja.Callable
}

func newModuleSystem(dir string, runtime *goja.Runtime) *moduleSystem {
	return &moduleSystem{
		dir:      dir,
		runtime:  runtime,
		registry: make(map[string]*moduleRecord),
	}
}

func (m *moduleSystem) resolve(path string) string {
	path = strings.TrimSuffix(path, ".js")
	return filepath.Join(m.dir, filepath.FromSlash(path)+".js")
}

func (m *moduleSystem) evaluate(path string) (*moduleRecord, error) {
	full := m.resolve(path)
	data, err := os.ReadFile(full)
	if err != nil {
		return nil, fmt.Errorf("read module %s: %w", path, err)
	}

	record, exists := m.registry[path]
	if !exists {
		record = &moduleRecord{
			module:  m.runtime.NewObject(),
			exports: m.runtime.NewObject(),
		}
		record.module.Set("exports", record.exports)
		hot := m.runtime.NewObject()
		hot.Set("accept", func(call goja.FunctionCall) goja.Value {
			if fn, ok := goja.AssertFunction(call.Argument(0)); ok {
				record.accepts = append(record.accepts, fn)
			}
			return goja.Undefined()
		})
		hot.Set("on", func(call goja.FunctionCall) goja.Value {
			return goja.Undefined()
		})
		record.module.Set("hot", hot)
		m.registry[path] = record
	}
	record.accepts = record.accepts[:0]

	source := string(data)
	wrapped := fmt.Sprintf(`(function(exports, require, module, __filename, __dirname) {
%s
})`, source)
	value, err := m.runtime.RunScript(full, wrapped)
	if err != nil {
		return nil, err
	}
	fn, ok := goja.AssertFunction(value)
	if !ok {
		return nil, fmt.Errorf("module %s is not a function", path)
	}

	require := func(call goja.FunctionCall) goja.Value {
		dep := call.Argument(0).String()
		loaded, err := m.require(dep, path)
		if err != nil {
			panic(m.runtime.ToValue(err.Error()))
		}
		return loaded
	}
	if _, err := fn(goja.Undefined(), record.exports, m.runtime.ToValue(require), record.module,
		m.runtime.ToValue(full), m.runtime.ToValue(filepath.Dir(full))); err != nil {
		return nil, err
	}
	if info, err := os.Stat(full); err == nil {
		record.modTime = info.ModTime()
	}
	return record, nil
}

func (m *moduleSystem) require(dep, from string) (goja.Value, error) {
	resolved := m.resolveDependency(dep, from)
	if record, ok := m.registry[resolved]; ok {
		return record.module.Get("exports"), nil
	}
	record, err := m.evaluate(resolved)
	if err != nil {
		return nil, err
	}
	return record.module.Get("exports"), nil
}

func (m *moduleSystem) resolveDependency(dep, from string) string {
	if strings.HasPrefix(dep, ".") {
		base := filepath.Dir(from)
		return filepath.ToSlash(filepath.Join(base, dep))
	}
	return dep
}

// reloadChanged re-evaluates modules whose files changed and fires their accept callbacks.
func (m *moduleSystem) reloadChanged() {
	for path, record := range m.registry {
		full := m.resolve(path)
		info, err := os.Stat(full)
		if err != nil || !info.ModTime().After(record.modTime) {
			continue
		}
		log.Printf("hmr: reloading %s", path)
		fresh, err := m.evaluate(path)
		if err != nil {
			log.Printf("hmr: reload %s: %v", path, err)
			continue
		}
		for _, accept := range fresh.accepts {
			if _, err := accept(goja.Undefined(), fresh.module.Get("exports")); err != nil {
				log.Printf("hmr: accept %s: %v", path, err)
			}
		}
	}
}

// watchLoop polls for changes and reloads on the UI thread via the reload channel.
func (m *moduleSystem) watchLoop(notify func()) {
	for {
		time.Sleep(200 * time.Millisecond)
		if m.hasChanges() {
			notify()
		}
	}
}

func (m *moduleSystem) hasChanges() bool {
	for path, record := range m.registry {
		full := m.resolve(path)
		info, err := os.Stat(full)
		if err == nil && info.ModTime().After(record.modTime) {
			return true
		}
	}
	return false
}
