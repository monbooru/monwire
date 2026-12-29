package loader

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestATaggerRuleMovesOrDropsItsLabel(t *testing.T) {
	for text, want := range map[string]bool{
		`{"tagger": "wd", "label": "a", "category": "meta"}`:                              true,
		`{"tagger": "wd", "label": "a", "category": "meta", "rename": "b"}`:               true,
		`{"tagger": "wd", "label": "a", "drop": true}`:                                    true,
		`{"tagger": "wd", "category": "meta"}`:                                            false,
		`{"tagger": "wd", "label": "a"}`:                                                  false,
		`{"tagger": "wd", "label": "a", "rename": "b"}`:                                   false,
		`{"tagger": "wd", "label": "a", "rename": "b", "drop": true}`:                     false,
		`{"tagger": "wd", "label": "a", "category": "meta", "drop": true}`:                false,
		`{"tagger": "wd", "label": "a", "category": "meta", "rename": "b", "drop": true}`: false,
	} {
		var r SetRule
		if err := json.Unmarshal([]byte(text), &r); err != nil {
			t.Fatal(err)
		}
		if got := r.TaggerShaped(); got != want {
			t.Errorf("%s: %v, want %v", text, got, want)
		}
	}
}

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
