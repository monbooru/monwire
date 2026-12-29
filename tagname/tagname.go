// Package tagname holds the tag name rules both apps spell by, so a tag one
// sends is the tag the other holds; Vectors pins them.
package tagname

import (
	_ "embed"
	"regexp"
	"strings"
	"unicode"
)

// Vectors is tagnames.json: names and forms as typed, each with what it
// must become, for the apps' own tests to hold their spelling to.
//
//go:embed tagnames.json
var Vectors []byte

const tagReserved = `"*`

// keep lists the reserved runes that stay as written. An '_' typed at
// either end stays: trimming is the caller's.
func Fold(name, keep string) string {
	name = strings.ToLower(name)
	var b strings.Builder
	b.Grow(len(name))
	pendingFold := false
	for _, r := range name {
		switch {
		case unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Co):
		case unicode.IsSpace(r) || (strings.ContainsRune(tagReserved, r) && !strings.ContainsRune(keep, r)):
			pendingFold = true
		default:
			if pendingFold && b.Len() > 0 {
				b.WriteByte('_')
			}
			pendingFold = false
			b.WriteRune(r)
		}
	}
	return b.String()
}

// A name as it is stored and sent. It may return "".
func Normalize(name string) string { return strings.Trim(Fold(name, ""), "_") }

// A prefix isCategory does not know ("nier:automata") stays part of the
// name. isCategory is asked only of a non-empty prefix; nil knows none.
func CutCategory(form string, isCategory func(string) bool) (category, name string, ok bool) {
	form = strings.TrimSpace(form)
	prefix, rest, cut := strings.Cut(form, ":")
	if !cut || prefix == "" || isCategory == nil {
		return "", form, false
	}
	if category = strings.ToLower(prefix); !isCategory(category) {
		return "", form, false
	}
	return category, rest, true
}

func Form(category, name string) string {
	switch {
	case category == "" || name == "":
		return ""
	case category == "general":
		return name
	}
	return category + ":" + name
}

func FoldForm(form, keep string, isCategory func(string) bool) string {
	category, name, ok := CutCategory(form, isCategory)
	name = strings.Trim(Fold(name, keep), "_")
	if !ok {
		return name
	}
	return Form(category, name)
}

// A form as it is stored and sent.
func NormalizeForm(form string, isCategory func(string) bool) string {
	return FoldForm(form, "", isCategory)
}

// The charset monbooru stored names in before it was widened; a name stored
// then was never rewritten.
var (
	legacyDisallowed = regexp.MustCompile(`[^a-z0-9_()!@#$.~+:?<>=^-]+`)
	underscoreRuns   = regexp.MustCompile(`_+`)
)

const legacyDecoration = "_()!@#$.~+:-"

// LegacyFold returns the spelling a name or a form was stored under then, ""
// when it was refused.
func LegacyFold(name string) string {
	name = legacyDisallowed.ReplaceAllString(name, "_")
	name = underscoreRuns.ReplaceAllString(name, "_")
	if strings.Trim(name, legacyDecoration) == "" {
		return ""
	}
	return strings.Trim(name, "_")
}

// InLegacyCharset is false for a name the old charset could not hold as it
// is, which LegacyFold alone does not tell: it folds "a__b" too.
func InLegacyCharset(name string) bool { return !legacyDisallowed.MatchString(name) }
