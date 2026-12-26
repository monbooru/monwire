package plugin

import (
	"slices"
	"testing"
)

func TestSlotsListsEveryRuleSorted(t *testing.T) {
	got := Monbooru.SlotNames()
	if len(got) != len(Monbooru.Slots) || !slices.IsSorted(got) {
		t.Fatalf("Slots() = %v", got)
	}
	for _, s := range []string{SlotDetailActions, SlotNav, SlotStatus} {
		if !slices.Contains(got, s) {
			t.Errorf("Slots() leaves out %s", s)
		}
	}
}

func TestLabelsAndInKeepTheFilesOrder(t *testing.T) {
	m := Manifest{Slots: []Slot{
		{ID: "a", Slot: SlotNav, Label: "Two"},
		{ID: "b", Slot: SlotStatus},
		{ID: "c", Slot: SlotNav, Label: "One"},
		{ID: "d", Slot: SlotSort, Label: "Two"},
	}}
	if got := m.Labels(); !slices.Equal(got, []string{"Two", "One"}) {
		t.Errorf("Labels() = %v", got)
	}
	var ids []string
	for _, s := range m.In(SlotNav) {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"a", "c"}) {
		t.Errorf("In(nav) = %v", ids)
	}
	if got := m.In(SlotBatchBar); got != nil {
		t.Errorf("In(batch-bar) = %v", got)
	}
}

func TestValidKeyIsLowerSnakeCase(t *testing.T) {
	for key, want := range map[string]bool{"a": true, "max_items": true, "a9": true, "": false, "9a": false, "A": false, "a-b": false, "a b": false} {
		if ValidKey(key) != want {
			t.Errorf("ValidKey(%q) = %v", key, !want)
		}
	}
}

func TestSettingsFindByKey(t *testing.T) {
	s := Settings{{Key: "a", Type: TypeInt}, {Key: "b", Type: TypeBool}}
	if got, ok := s.Find("b"); !ok || got.Type != TypeBool {
		t.Errorf("Find(b) = %+v, %v", got, ok)
	}
	if _, ok := s.Find("c"); ok {
		t.Error("Find(c) found a setting")
	}
}

func TestAHostSpellsItsEnvironmentAndHeaders(t *testing.T) {
	if got := Monbooru.Env(EnvPluginData); got != "MONBOORU_PLUGIN_DATA" {
		t.Errorf("Env = %q", got)
	}
	if got := Monbooru.Header(HeaderPluginBase); got != "X-Monbooru-Plugin-Base" {
		t.Errorf("Header = %q", got)
	}
	if got := Monbooru.Header(HeaderCeiling); got != "X-Monbooru-Ceiling" {
		t.Errorf("Header = %q", got)
	}
}
