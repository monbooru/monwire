package loader

import (
	"strings"
	"testing"
)

func TestValidateViaRefusesWhatBreaksTheSourceSelector(t *testing.T) {
	for _, ok := range []string{"", "monloader", "my_app", strings.Repeat("字", maxVia)} {
		if err := ValidateVia(ok); err != nil {
			t.Errorf("ValidateVia(%q) = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"a b", "a\tb", `a"b`, "a'b", "a<b", "a]b", `a\b`, strings.Repeat("字", maxVia+1)} {
		if err := ValidateVia(bad); err == nil {
			t.Errorf("ValidateVia(%q) = nil, want an error", bad)
		}
	}
}
