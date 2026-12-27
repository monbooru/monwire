// Package loader holds what monbooru and monloader say to each other
// beyond a send: lookups, pushes, tag rules and the PTR.
package loader

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/monbooru/monwire"
)

const KindLookup = "lookup"

const (
	RuleNone   = "none"
	RuleDrop   = "drop"
	RuleRename = "rename"
	RuleMove   = "move"

	ListGlobal = "global"
	ListSite   = "site"
)

// A lookup trail names each backend it tried; monbooru splits the trail on
// these.
const (
	TrailPTR      = "Public Tag Repository"
	TrailIQDB     = "iqdb"
	TrailSauceNAO = "saucenao"
)

// Via is the origin monloader stamps on a pushed image and the tagger name
// on its tags; SourcePTR is the source label of tags the PTR supplied.
const (
	Via       = monwire.AppMonloader
	SourcePTR = "ptr"
)

const (
	LookupBooru = "booru"
	LookupPTR   = "ptr"
	LookupAll   = "all"
)

// Trail entries are "<backend>: <reason>", joined by TrailSeparator.
const (
	TrailSeparator = "; "
	TrailMatch     = ": match"
	TrailSkipped   = "skipped"
)

type ResolveStatus string

const (
	ResolveExists   ResolveStatus = "exists"
	ResolveAlias    ResolveStatus = "alias"
	ResolveRejected ResolveStatus = "rejected"
	ResolveNew      ResolveStatus = "new"
	ResolveRefused  ResolveStatus = "refused"
)

type PTRState string

const (
	PTRDisabled PTRState = "disabled"
	PTROpening  PTRState = "opening"
	PTRSyncing  PTRState = "syncing"
	PTRReady    PTRState = "ready"
	PTRPaused   PTRState = "paused"
	PTRError    PTRState = "error"
)

const (
	MaxPTRHashes      = 100
	MaxPTRTags        = 500
	PTRSearchLimit    = 20
	MaxPTRSearchLimit = 50
	MaxRuleNames      = 50
)

// A contains search whose name has no category: prefix to bound it is
// refused with CodeNamespaceRequired.
const (
	SearchContains        = "contains"
	CodeNamespaceRequired = "namespace_required"
)

const (
	ContribMappingAdd      = "mapping_add"
	ContribMappingPetition = "mapping_petition"
	ContribSibling         = "sibling"
	ContribParent          = "parent"
	ContribSiblingPetition = "sibling_petition"
	ContribParentPetition  = "parent_petition"
)

type ContribState string

const (
	ContribStaged           ContribState = "staged"
	ContribDuplicate        ContribState = "duplicate"
	ContribInvalidReason    ContribState = "invalid_reason"
	ContribIneligible       ContribState = "ineligible"
	ContribAlreadyKnown     ContribState = "already_known"
	ContribAlreadySuggested ContribState = "already_suggested"
	ContribNotOnPTR         ContribState = "not_on_ptr"
	ContribConflict         ContribState = "conflict"
	ContribPending          ContribState = "pending"
)

const (
	PairSuggest    = "suggest"
	PairPetition   = "petition"
	PairPending    = "pending"
	PairConflict   = "conflict"
	PairCovered    = "covered"
	PairIneligible = "ineligible"
)

type PreviewState string

const (
	PreviewNew        PreviewState = "new"
	PreviewKnown      PreviewState = "known"
	PreviewUnsent     PreviewState = "unsent"
	PreviewIneligible PreviewState = "ineligible"
	PreviewFiltered   PreviewState = "filtered"
)

const ContribSendBudget = 10 * time.Second

// Field caps in runes: monbooru refuses a longer value.
const (
	MaxCollection  = 200
	MaxCommentary  = 10000
	MaxDText       = 40000
	MaxOriginal    = 2048
	MaxSourceLabel = 200
	maxVia         = 200
	MaxPostExt     = 16
	MaxMD5         = 64
	MaxPostID      = 64
	MaxURL         = 2048
)

// monbooru selects the tag-source group with [data-source="<via>"], so
// whitespace or a quote there breaks the selector.
func ValidateVia(via string) error {
	if utf8.RuneCountInString(via) > maxVia {
		return fmt.Errorf("via must be %d characters or less", maxVia)
	}
	for _, r := range via {
		switch r {
		case ' ', '\t', '\n', '\r', '"', '\'', '<', '>', '[', ']', '\\':
			return fmt.Errorf("via must not contain whitespace or any of: \" ' < > [ ] \\")
		}
	}
	return nil
}
