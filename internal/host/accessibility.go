package host

import (
	"fmt"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

type accessibilitySurface interface {
	updateAccessibility(ui.AccessibilityTree)
}

func (app *application) accessibilitySnapshot() (ui.AccessibilityTree, error) {
	if !app.nativeEnabled || app.nativeUI == nil {
		return ui.AccessibilityTree{}, fmt.Errorf("native accessibility is unavailable")
	}
	return app.nativeUI.AccessibilityTree(), nil
}

func accessibilityActionSupported(node ui.AccessibleNode, action string) bool {
	for _, candidate := range node.Actions {
		if candidate == action {
			return true
		}
	}
	return false
}

func (app *application) performAccessibilityAction(id int, action, value string) error {
	tree, err := app.accessibilitySnapshot()
	if err != nil {
		return err
	}
	for _, node := range tree.Nodes {
		if node.ID != id {
			continue
		}
		if !accessibilityActionSupported(node, action) {
			return fmt.Errorf("accessibility action %q is unavailable for node %d", action, id)
		}
		if app.accessibilityAction == nil {
			return fmt.Errorf("native accessibility action handler is unavailable")
		}
		err := callJS(app.accessibilityAction, id, action, value)
		return err
	}
	return fmt.Errorf("accessible node %d was not found", id)
}
