package fs

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/r1cardohj/vuedraw/native"
)

type nativeFileRequest struct {
	Path     string `json:"path"`
	Base     string `json:"base"`
	Encoding string `json:"encoding"`
	Data     string `json:"data"`
}

func decodeNativeFileRequest(payload string) (nativeFileRequest, error) {
	request := nativeFileRequest{Base: "appData", Encoding: "utf8"}
	if err := json.Unmarshal([]byte(payload), &request); err != nil {
		return request, err
	}
	if request.Base == "" {
		request.Base = "appData"
	}
	if request.Encoding == "" {
		request.Encoding = "utf8"
	}
	if request.Path == "" {
		return request, fmt.Errorf("file path is required")
	}
	return request, nil
}

func resolveNativeFilePath(request nativeFileRequest) (string, error) {
	if request.Base == "absolute" {
		if !filepath.IsAbs(request.Path) {
			return "", fmt.Errorf("absolute file path required: %s", request.Path)
		}
		return filepath.Clean(request.Path), nil
	}
	if filepath.IsAbs(request.Path) {
		return "", fmt.Errorf("relative file path required for %s: %s", request.Base, request.Path)
	}

	var root string
	switch request.Base {
	case "appData":
		configured, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		executable, err := os.Executable()
		if err != nil {
			return "", err
		}
		applicationName := strings.TrimSuffix(filepath.Base(executable), filepath.Ext(executable))
		root = filepath.Join(configured, "VueDraw", applicationName)
	case "cwd":
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", err
		}
		root = workingDirectory
	default:
		return "", fmt.Errorf("unknown file base %q", request.Base)
	}

	resolved, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	candidate := filepath.Join(resolved, request.Path)
	relative, err := filepath.Rel(resolved, candidate)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes %s root", request.Base)
	}
	return candidate, nil
}

func nativeFileBytes(request nativeFileRequest) ([]byte, error) {
	if request.Encoding == "base64" {
		return base64.StdEncoding.DecodeString(request.Data)
	}
	if request.Encoding != "utf8" {
		return nil, fmt.Errorf("unknown file encoding %q", request.Encoding)
	}
	return []byte(request.Data), nil
}

// Register adds the filesystem commands to registry.
func Register(registry *native.Registry) {
	for _, method := range []string{"fs.readFile", "fs.writeFile", "fs.readDirectory", "fs.mkdir", "fs.remove", "fs.exists"} {
		method := method
		registry.MustRegister(method, native.StringHandler(func(payload string) (string, error) {
			return executeNativeFileMethod(method, payload)
		}))
	}
}

func executeNativeFileMethod(method, payload string) (string, error) {
	request, err := decodeNativeFileRequest(payload)
	if err != nil {
		return "", err
	}
	path, err := resolveNativeFilePath(request)
	if err != nil {
		return "", err
	}

	switch method {
	case "fs.readFile":
		contents, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if request.Encoding == "base64" {
			request.Data = base64.StdEncoding.EncodeToString(contents)
		} else if request.Encoding == "utf8" {
			request.Data = string(contents)
		} else {
			return "", fmt.Errorf("unknown file encoding %q", request.Encoding)
		}
		return string(mustJSON(map[string]string{"data": request.Data})), nil
	case "fs.writeFile":
		contents, err := nativeFileBytes(request)
		if err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		return "null", os.WriteFile(path, contents, 0o644)
	case "fs.readDirectory":
		entries, err := os.ReadDir(path)
		if err != nil {
			return "", err
		}
		result := make([]map[string]any, 0, len(entries))
		for _, entry := range entries {
			result = append(result, map[string]any{
				"name":        entry.Name(),
				"isDirectory": entry.IsDir(),
			})
		}
		return string(mustJSON(result)), nil
	case "fs.mkdir":
		return "null", os.MkdirAll(path, 0o755)
	case "fs.remove":
		return "null", os.RemoveAll(path)
	case "fs.exists":
		_, err := os.Stat(path)
		if err == nil {
			return "true", nil
		}
		if os.IsNotExist(err) {
			return "false", nil
		}
		return "", err
	default:
		return "", fmt.Errorf("unknown native method %q", method)
	}
}

func mustJSON(value any) []byte {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return encoded
}
