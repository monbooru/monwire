// Package monwire spells once the words the programs of the project say to
// each other. Respelling one is a break: it moves APIVersion in the app that
// answers it.
package monwire

import "fmt"

const (
	AppMonbooru  = "monbooru"
	AppMonloader = "monloader"
	AppMonworker = "monworker"
	AppMonsender = "monsender"
)

// Each app's default address for its peer assumes the other's default port.
const (
	PortMonbooru  = "8455"
	PortMonloader = "8456"
	PortMonworker = "8457"
)

const (
	ScopeRead   = "read"
	ScopeWrite  = "write"
	ScopeDelete = "delete"
)

const (
	PathHealth = "/health"
	PathAPI    = "/api/v1/"
)

type Error struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

const (
	CodeInvalidRequest = "invalid_request"
	CodeNotFound       = "not_found"
	CodeConflict       = "conflict"
	CodeInternal       = "internal_error"
	CodeFileTooLarge   = "file_too_large"
	CodeSetupRequired  = "setup_required"

	CodeAPIDisabled       = "api_disabled"
	CodeUnauthorized      = "unauthorized"
	CodeInsufficientScope = "insufficient_scope"
)

// Info is what GET /api/v1/ answers. The two addresses are the ones a client
// uses, "" when the app that answers knows none.
type Info struct {
	API          string `json:"api"`
	Version      string `json:"version"`
	Docs         string `json:"docs"`
	OpenAPI      string `json:"openapi"`
	MonbooruURL  string `json:"monbooru_url"`
	MonloaderURL string `json:"monloader_url"`
}

// Every field is optional: an older peer may send none of them.
type Health struct {
	App              string `json:"app,omitempty"`
	Status           string `json:"status"`
	Version          string `json:"version"`
	GalleryDLVersion string `json:"gallerydl_version,omitempty"`
	API              int    `json:"api,omitempty"`
	MinPeerAPI       int    `json:"min_peer_api,omitempty"`
}

// APIMismatch is empty when self and the peer can work together, or when
// the peer predates the fields.
func (h Health) APIMismatch(self string, api, minPeer int) string {
	if h.API == 0 || (h.API >= minPeer && h.MinPeerAPI <= api) {
		return ""
	}
	return fmt.Sprintf("api mismatch: it speaks api %d and drives %d or newer, this %s speaks %d and drives %d or newer",
		h.API, h.MinPeerAPI, self, api, minPeer)
}
