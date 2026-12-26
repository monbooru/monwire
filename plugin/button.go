package plugin

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Button is a contract 1 plugin's button: its pairing offer lists them, and
// the host keeps them with the plugin.
type Button struct {
	Slot  string `toml:"slot" json:"slot"`
	Label string `toml:"label" json:"label"`
	Mode  string `toml:"mode" json:"mode"`
	Path  string `toml:"path,omitempty" json:"path,omitempty"`
	Media string `toml:"media,omitempty" json:"media,omitempty"`
}

func (b Button) AppliesTo(kind string) bool {
	return Slot{Media: b.Media}.AppliesTo(kind)
}

// The limits of a contract 1 offer.
const (
	MaxButtonLabel = 24
	MaxVersion     = 32
	maxSlotButtons = 4
)

func (h Host) ValidateButton(b Button) error {
	if b.Slot != SlotDetailActions && b.Slot != SlotBatchBar {
		return fmt.Errorf("unknown slot %q", b.Slot)
	}
	if b.Mode != ModeOpen && b.Mode != ModeRelay {
		return fmt.Errorf("unknown mode %q", b.Mode)
	}
	// A batch-bar click carries a scope, which a page cannot receive.
	if b.Mode == ModeOpen && b.Slot != SlotDetailActions {
		return fmt.Errorf("open mode is only valid on %s", SlotDetailActions)
	}
	label := strings.TrimSpace(b.Label)
	if label == "" || utf8.RuneCountInString(label) > MaxButtonLabel {
		return fmt.Errorf("label must be 1-%d characters", MaxButtonLabel)
	}
	if b.Media != "" {
		for _, v := range strings.Split(b.Media, ",") {
			if kind := strings.TrimSpace(v); !slices.Contains(h.Media, kind) {
				return fmt.Errorf("unknown media %q", kind)
			}
		}
	}
	// A relay with no path posts to the peer base.
	if b.Path == "" && b.Mode == ModeOpen {
		return fmt.Errorf("open mode needs a path")
	}
	if b.Path != "" && !strings.HasPrefix(b.Path, "/") {
		return fmt.Errorf("path %q must start with /", b.Path)
	}
	for _, v := range varRe.FindAllString(b.Path, -1) {
		if !slices.Contains(h.ButtonVars, v) {
			return fmt.Errorf("unknown substitution variable %s", v)
		}
	}
	return nil
}

func (h Host) ValidateButtons(buttons []Button) error {
	perSlot := map[string]int{}
	for _, b := range buttons {
		if err := h.ValidateButton(b); err != nil {
			return err
		}
		perSlot[b.Slot]++
		if perSlot[b.Slot] > maxSlotButtons {
			return fmt.Errorf("at most %d buttons per slot", maxSlotButtons)
		}
	}
	return nil
}
