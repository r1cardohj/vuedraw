package vuedraw

import (
	"fmt"
	"os"
	"path/filepath"
)

type bundleMode int

const (
	bundleAuto bundleMode = iota
	bundleFile
	bundleEmbedded
	bundleAppended
)

// Bundle selects where the application JavaScript bundle is loaded from.
// The zero value reads a bundle appended to the executable, falling back to
// an app.js file next to the executable.
type Bundle struct {
	mode   bundleMode
	path   string
	source string
}

// BundleFile loads the bundle from an external file at path.
func BundleFile(path string) Bundle {
	return Bundle{mode: bundleFile, path: path}
}

// BundleEmbedded uses source as the bundle, typically from go:embed.
func BundleEmbedded(source string) Bundle {
	return Bundle{mode: bundleEmbedded, source: source}
}

// BundleAppended reads a bundle appended to the running executable.
// It fails if no appended bundle is present.
func BundleAppended() Bundle {
	return Bundle{mode: bundleAppended}
}

func resolveBundlePath(configuredPath, executablePath string) string {
	if configuredPath != "" {
		return configuredPath
	}
	return filepath.Join(filepath.Dir(executablePath), "app.js")
}

func resolveBundle(bundle Bundle, watch bool, executablePath string) (name, source, watchPath string, err error) {
	switch bundle.mode {
	case bundleEmbedded:
		if watch {
			return "", "", "", fmt.Errorf("watching requires an external bundle file")
		}
		return "app.js", bundle.source, "", nil
	case bundleAppended:
		if watch {
			return "", "", "", fmt.Errorf("watching requires an external bundle file")
		}
		source, err := readAppendedBundle(executablePath)
		if err != nil {
			return "", "", "", err
		}
		if source == "" {
			return "", "", "", fmt.Errorf("no application bundle appended to %q", executablePath)
		}
		return "app.js", source, "", nil
	case bundleFile:
		return readBundleFile(bundle.path, watch)
	default:
		source, err := readAppendedBundle(executablePath)
		if err != nil {
			return "", "", "", err
		}
		if source != "" {
			if watch {
				return "", "", "", fmt.Errorf("watching requires an external bundle file")
			}
			return "app.js", source, "", nil
		}
		return readBundleFile(resolveBundlePath("", executablePath), watch)
	}
}

func readBundleFile(path string, watch bool) (name, source, watchPath string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", "", fmt.Errorf("read application bundle %q: %w", path, err)
	}
	if watch {
		watchPath = path
	}
	return path, string(data), watchPath, nil
}
