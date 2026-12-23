package script_test

import (
	"os/exec"
	"strings"
	"testing"
)

// the script module needs no page: nothing of the web panel is among what it imports
func TestScriptHasNoPage(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "github.com/almerlucke/psalm/modules/patchbay/script").Output()
	if err != nil {
		t.Skip("go list:", err)
	}
	for _, dep := range strings.Fields(string(out)) {
		if dep == "github.com/almerlucke/psalm/modules/controls/panel" || dep == "net/http" || strings.HasSuffix(dep, "/editor") || strings.HasSuffix(dep, "/dxeditor") || strings.HasSuffix(dep, "/shapeview") {
			t.Errorf("imports %s", dep)
		}
	}
}
