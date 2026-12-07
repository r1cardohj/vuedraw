package host

import (
	"encoding/json"
	"path/filepath"
	"strings"

	vuedrawnative "github.com/r1cardohj/vuedraw/native"
)

type dialogFilter struct {
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
}

type dialogOptions struct {
	Title       string         `json:"title"`
	DefaultPath string         `json:"defaultPath"`
	Filters     []dialogFilter `json:"filters"`
	Multiple    bool           `json:"multiple"`
}

type dialogResult struct {
	Canceled bool     `json:"canceled"`
	Paths    []string `json:"paths,omitempty"`
}

func (app *application) registerDialogCommands() {
	app.commands.MustRegister("dialog.openFile", vuedrawnative.StringHandler(app.handleDialogOpenFile))
	app.commands.MustRegister("dialog.saveFile", vuedrawnative.StringHandler(app.handleDialogSaveFile))
	app.commands.MustRegister("dialog.openDirectory", vuedrawnative.StringHandler(app.handleDialogOpenDirectory))
}

func parseDialogOptions(payload string) (dialogOptions, error) {
	var opts dialogOptions
	if payload == "" || payload == "null" {
		return opts, nil
	}
	if err := json.Unmarshal([]byte(payload), &opts); err != nil {
		return dialogOptions{}, err
	}
	return opts, nil
}

func encodeDialogResult(result dialogResult) (string, error) {
	encoded, err := json.Marshal(result)
	return string(encoded), err
}

func (app *application) handleDialogOpenFile(payload string) (string, error) {
	opts, err := parseDialogOptions(payload)
	if err != nil {
		return "", err
	}
	result, err := nativeOpenFileDialog(app, opts)
	if err != nil {
		return "", err
	}
	return encodeDialogResult(result)
}

func (app *application) handleDialogSaveFile(payload string) (string, error) {
	opts, err := parseDialogOptions(payload)
	if err != nil {
		return "", err
	}
	result, err := nativeSaveFileDialog(app, opts)
	if err != nil {
		return "", err
	}
	return encodeDialogResult(result)
}

func (app *application) handleDialogOpenDirectory(payload string) (string, error) {
	opts, err := parseDialogOptions(payload)
	if err != nil {
		return "", err
	}
	result, err := nativeOpenDirectoryDialog(app, opts)
	if err != nil {
		return "", err
	}
	return encodeDialogResult(result)
}

func dialogDefaultDirectory(path string) string {
	if path == "" {
		return ""
	}
	cleaned := filepath.Clean(path)
	if strings.HasSuffix(path, string(filepath.Separator)) || strings.HasSuffix(path, "/") || strings.HasSuffix(path, "\\") {
		return cleaned
	}
	ext := filepath.Ext(cleaned)
	if ext != "" {
		return filepath.Dir(cleaned)
	}
	return cleaned
}

func dialogDefaultFileName(path string) string {
	if path == "" {
		return ""
	}
	cleaned := filepath.Clean(path)
	if strings.HasSuffix(path, string(filepath.Separator)) || strings.HasSuffix(path, "/") || strings.HasSuffix(path, "\\") {
		return ""
	}
	if filepath.Ext(cleaned) == "" {
		return ""
	}
	return filepath.Base(cleaned)
}

func normalizeDialogExtensions(extensions []string) []string {
	out := make([]string, 0, len(extensions))
	for _, ext := range extensions {
		ext = strings.TrimSpace(ext)
		ext = strings.TrimPrefix(ext, "*.")
		ext = strings.TrimPrefix(ext, ".")
		if ext == "" || ext == "*" {
			continue
		}
		out = append(out, ext)
	}
	return out
}
