package plugin

import (
	"net/textproto"
	"slices"
	"strings"

	"github.com/monbooru/monwire"
)

// Host is the vocabulary of the app a plugin runs in. Name spells the
// environment, the headers and the relay's version field a plugin reads; the
// rest is what a manifest is checked against.
type Host struct {
	Name string
	// Media are the kinds a slot's media may name.
	Media []string
	// Events are the types a plugin may hear, in the order a consent lists
	// them.
	Events []string
	// GrantWords and EventWords are what a consent says of a grant and of
	// an event.
	GrantWords, EventWords map[string]string
	// ButtonVars are the variables a contract 1 button's path may hold.
	ButtonVars []string
	// Reserved are the names the apps, the host's routes or its tag sources
	// already hold.
	Reserved []string
	Slots    map[string]SlotRule
}

// What a plugin's process finds in its environment, each after the host's
// name: Env(EnvURL) is MONBOORU_URL for monbooru.
const (
	EnvURL        = "URL"
	EnvToken      = "TOKEN"
	EnvPlugin     = "PLUGIN"
	EnvPluginData = "PLUGIN_DATA"
	EnvContract   = "CONTRACT"
)

// The headers a plugin reads, each after X- and the host's name:
// Header(HeaderCeiling) is X-Monbooru-Ceiling for monbooru.
const (
	HeaderCeiling    = "Ceiling"
	HeaderPluginBase = "Plugin-Base"
)

func (h Host) Env(word string) string { return strings.ToUpper(h.Name) + "_" + word }

func (h Host) Header(word string) string {
	return textproto.CanonicalMIMEHeaderKey("X-" + h.Name + "-" + word)
}

// SlotNames are the host's slot names, sorted.
func (h Host) SlotNames() []string {
	out := make([]string, 0, len(h.Slots))
	for name := range h.Slots {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func (h Host) ReservedName(name string) bool { return slices.Contains(h.Reserved, name) }

var Monbooru = Host{
	Name:  monwire.AppMonbooru,
	Media: []string{"image", "archive", "animated"},
	Events: []string{
		EventImageAdded, EventImageTags, EventImageChanged, EventImageMoved, EventImageReplaced,
		EventImageMissing, EventImageFound, EventImageDeleted,
		EventCollectionCreated, EventCollectionRenamed, EventCollectionMembers, EventCollectionDissolved,
		EventTagRenamed, EventTagMerged, EventTagDeleted, EventTagAliased, EventTagImplied,
		EventRelationChanged,
	},
	GrantWords: map[string]string{
		GrantRead:   "read the library",
		GrantWrite:  "edit tags and fields, move and rename files",
		GrantDelete: "delete images, tags and collections",
		GrantInfer:  "run models on your workers",
	},
	EventWords: map[string]string{
		EventImageAdded:          "images added",
		EventImageTags:           "tags changed on an image",
		EventImageChanged:        "an image's fields changed",
		EventImageMoved:          "files moved",
		EventImageReplaced:       "files replaced",
		EventImageMissing:        "files gone missing",
		EventImageFound:          "missing files found",
		EventImageDeleted:        "images deleted",
		EventCollectionCreated:   "collections created",
		EventCollectionRenamed:   "collections renamed",
		EventCollectionMembers:   "collections filled or emptied",
		EventCollectionDissolved: "collections dissolved",
		EventTagRenamed:          "tags renamed",
		EventTagMerged:           "tags merged",
		EventTagDeleted:          "tags deleted",
		EventTagAliased:          "aliases changed",
		EventTagImplied:          "implications changed",
		EventRelationChanged:     "relations changed",
	},
	ButtonVars: []string{VarImageID, VarGallery, VarBackURL},
	Reserved:   []string{monwire.AppMonbooru, monwire.AppMonloader, monwire.AppMonworker, "api", "automation", "default", "ptr", "user"},
	Slots: map[string]SlotRule{
		SlotDetailActions:     {Modes: []string{ModeRelay, ModeOpen}, Label: true, Media: true, Vars: []string{VarGallery, VarImageID, VarSHA256, VarBackURL}},
		SlotDetailPanel:       {Path: true, Label: true, Media: true, Vars: []string{VarGallery, VarImageID, VarSHA256}},
		SlotBatchBar:          {Modes: []string{ModeRelay}, Label: true, Media: true, Vars: []string{VarGallery}},
		SlotSort:              {Label: true},
		SlotViewerVariant:     {Path: true, Label: true, Media: true, Vars: []string{VarGallery, VarImageID, VarSHA256}},
		SlotViewerActions:     {Modes: []string{ModeRelay}, Label: true, Media: true, Vars: []string{VarGallery, VarImageID}},
		SlotTagActions:        {Modes: []string{ModeRelay}, Label: true, Vars: []string{VarGallery, VarTag}},
		SlotTagPanel:          {Path: true, Label: true, Vars: []string{VarGallery, VarTag}},
		SlotCollectionActions: {Modes: []string{ModeRelay}, Label: true, Vars: []string{VarGallery, VarCollection}},
		SlotRelationsActions:  {Modes: []string{ModeRelay}, Label: true, Vars: []string{VarGallery, VarA, VarB}},
		SlotRelationsPanel:    {Path: true, Label: true, Vars: []string{VarGallery, VarA, VarB}},
		SlotNav:               {Path: true, Label: true, Vars: []string{VarGallery}},
		SlotSchedule:          {Path: true, Label: true},
		SlotStatus:            {Path: true},
	},
}
