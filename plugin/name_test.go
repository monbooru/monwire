package plugin

import (
	"strings"
	"testing"

	"github.com/monbooru/monwire"
)

func TestAPluginNameIsShortAndPlain(t *testing.T) {
	for name, want := range map[string]bool{"simple-edit": true, "a_b2": true, "x.y": false, "Upper": false, "-x": false, strings.Repeat("a", 33): false} {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v", name, got)
		}
	}
	for _, name := range []string{"user", "ptr", monwire.AppMonworker, "automation"} {
		if !Monbooru.ReservedName(name) {
			t.Errorf("%s is a tag source monbooru holds, and a plugin can take it", name)
		}
	}
	if !Monbooru.ReservedName(monwire.AppMonloader) || Monbooru.ReservedName("simple-edit") {
		t.Error("the reserved names are not the apps' and the routes'")
	}
}
