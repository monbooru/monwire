package plugin

import (
	"strings"
	"testing"
)

func TestAButtonIsCheckedAsAnOfferListsIt(t *testing.T) {
	relay := Button{Slot: SlotBatchBar, Label: "rotate", Mode: ModeRelay}
	for _, c := range []struct {
		buttons []Button
		refused string
	}{
		{[]Button{relay, {Slot: SlotDetailActions, Label: "edit", Mode: ModeOpen, Path: "/edit/{image_id}?g={gallery}", Media: "image, animated"}}, ""},
		{[]Button{{Slot: SlotSort, Label: "x", Mode: ModeRelay}}, "unknown slot"},
		{[]Button{{Slot: SlotBatchBar, Label: "x", Mode: ModeOpen, Path: "/x"}}, "open mode is only valid"},
		{[]Button{{Slot: SlotBatchBar, Label: strings.Repeat("x", MaxButtonLabel+1), Mode: ModeRelay}}, "label must be"},
		{[]Button{{Slot: SlotBatchBar, Label: "x", Mode: ModeRelay, Media: "video"}}, "unknown media"},
		{[]Button{{Slot: SlotDetailActions, Label: "x", Mode: ModeOpen, Path: "/x/{sha256}"}}, "unknown substitution variable"},
		{[]Button{relay, relay, relay, relay, relay}, "at most 4 buttons"},
	} {
		err := Monbooru.ValidateButtons(c.buttons)
		if c.refused == "" && err != nil || c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)) {
			t.Errorf("%+v: %v, want %q", c.buttons, err, c.refused)
		}
	}
}

func TestAButtonWithNoMediaAppliesToEveryKind(t *testing.T) {
	b := Button{Media: "archive"}
	if !(Button{}).AppliesTo("image") || b.AppliesTo("image") || !b.AppliesTo("archive") {
		t.Error("a button's media picks the kinds it shows on")
	}
}
