// Package install holds the words of an install from the registry and of
// what it put in place: themes, plugins, models, workers.
package install

const CodeNotAllowed = "install_not_allowed"

type State string

const (
	Installed State = "installed"
	Partial   State = "partial"
	Failing   State = "failing"
	Waiting   State = "waiting"
	Running   State = "running"
	Stopped   State = "stopped"
	// Starting is a plugin running that has not said hello yet,
	// AsksMore one whose update asks for more than was approved.
	Starting State = "starting"
	AsksMore State = "asks_more"
)

type WorkerState string

const (
	WorkerOnline  WorkerState = "online"
	WorkerOffline WorkerState = "offline"
	WorkerPaused  WorkerState = "paused"
	WorkerAsleep  WorkerState = "asleep"
)

// ReasonWithdrawn is the reason an install state gives a plugin or a model
// monbooru turned off because the registry's manifest withdraws it.
const ReasonWithdrawn = "withdrawn by the registry"

type Theme struct {
	Name    string `json:"name"`
	Builtin bool   `json:"builtin"`
	Active  bool   `json:"active"`
	SHA256  string `json:"sha256,omitempty"`
	// Edited names the files of the theme's folder that its install did not
	// write as they are, every file of one put there by hand.
	Edited []string `json:"edited,omitempty"`
}

type Plugin struct {
	Name   string `json:"name"`
	State  State  `json:"state"`
	Reason string `json:"reason,omitempty"`
	// SHA256 is of the archive it was installed from, empty for a folder put
	// there by hand.
	SHA256 string `json:"sha256,omitempty"`
}

// PluginAsset is one platform's build of a plugin, as the registry lists it.
type PluginAsset struct {
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Model struct {
	Name string `json:"name"`
	// Kind is empty for a tagger.
	Kind    string `json:"kind,omitempty"`
	State   State  `json:"state"`
	Reason  string `json:"reason,omitempty"`
	Enabled bool   `json:"enabled"`
}

type Result struct {
	OK     bool   `json:"ok"`
	Reason string `json:"reason,omitempty"`
}
