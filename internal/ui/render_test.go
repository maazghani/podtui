package ui

import (
	"strings"
	"testing"
)

func TestDemoRenderContainsBrandAndContainers(t *testing.T) {
	model := New(Options{Version: "test", DemoOnly: true})
	model.width = 160
	model.height = 48

	view := model.View()
	for _, want := range []string{"podtui", "running containers", "github-mcp", "Usage clues"} {
		if !strings.Contains(view, want) {
			t.Fatalf("rendered view missing %q", want)
		}
	}
}
