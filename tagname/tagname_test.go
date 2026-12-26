package tagname

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/monbooru/monwire/booru"
)

func isBuiltinCategory(c string) bool { return slices.Contains(booru.BuiltinCategories, c) }

func TestTagNameRulesMeetTheVectors(t *testing.T) {
	var v struct{ Names, Forms []struct{ In, Out string } }
	if err := json.Unmarshal(Vectors, &v); err != nil || len(v.Names) == 0 || len(v.Forms) == 0 {
		t.Fatalf("vectors = %+v, %v", v, err)
	}
	for _, c := range v.Names {
		if got := Normalize(c.In); got != c.Out {
			t.Errorf("Normalize(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
	for _, c := range append(v.Names, v.Forms...) {
		if got := NormalizeForm(c.In, isBuiltinCategory); got != c.Out {
			t.Errorf("NormalizeForm(%q) = %q, want %q", c.In, got, c.Out)
		}
	}
}

func TestFoldTagNameKeepsWhatItIsTold(t *testing.T) {
	cases := []struct{ in, keep, want string }{
		{`a "b" *c`, `"*`, `a_"b"_*c`},
		{`a "b" *c`, `*`, `a_b_*c`},
		{`a "b" *c`, ``, `a_b_c`},
		{"_lead ", `"*`, "_lead"},
	}
	for _, c := range cases {
		if got := Fold(c.in, c.keep); got != c.want {
			t.Errorf("Fold(%q, %q) = %q, want %q", c.in, c.keep, got, c.want)
		}
	}
	if got := FoldForm("Artist: * (VA)", "*", isBuiltinCategory); got != "artist:*_(va)" {
		t.Errorf("FoldForm keeping * = %q", got)
	}
}

func TestTagForm(t *testing.T) {
	cases := []struct{ category, name, want string }{
		{"general", "solo", "solo"},
		{"artist", "user_a", "artist:user_a"},
		{"", "solo", ""},
		{"artist", "", ""},
	}
	for _, c := range cases {
		if got := Form(c.category, c.name); got != c.want {
			t.Errorf("Form(%q, %q) = %q, want %q", c.category, c.name, got, c.want)
		}
	}
}

func TestCutTagCategory(t *testing.T) {
	var asked []string
	known := func(c string) bool { asked = append(asked, c); return c == "artist" }
	cases := []struct {
		in, category, name string
		ok                 bool
	}{
		{" Artist:Foo ", "artist", "Foo", true},
		{"nier:automata", "", "nier:automata", false},
		{":3", "", ":3", false},
		{"plain", "", "plain", false},
	}
	for _, c := range cases {
		category, name, ok := CutCategory(c.in, known)
		if category != c.category || name != c.name || ok != c.ok {
			t.Errorf("CutCategory(%q) = %q, %q, %v; want %q, %q, %v", c.in, category, name, ok, c.category, c.name, c.ok)
		}
	}
	if !slices.Equal(asked, []string{"artist", "nier"}) {
		t.Errorf("asked about %q, want only the non-empty prefixes", asked)
	}
	if _, name, ok := CutCategory("artist:foo", nil); ok || name != "artist:foo" {
		t.Errorf("a nil isCategory split %q", name)
	}
}
