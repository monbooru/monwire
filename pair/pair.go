// Package pair is the words of a pairing: the offer one program makes to
// another, the answer it polls for, and the routes that carry them.
package pair

const (
	PathRequest = "/api/v1/pair/request"
	PathStatus  = "/api/v1/pair/status"
	PathCheck   = "/api/v1/pair/check"
	PathRemove  = "/api/v1/pair/remove"
)

type State string

const (
	Pending  State = "pending"
	Approved State = "approved"
	Denied   State = "denied"
	Removed  State = "removed"
)

const (
	CodeAlreadyPaired = "already_paired"
	CodeTooMany       = "too_many_requests"
	CodeMintFailed    = "mint_failed"
	CodeRemoveFailed  = "remove_failed"
)

// Embedding it lets an app's own offer body pass where one is read.
type Request struct {
	App             string   `json:"app"`
	Label           string   `json:"label,omitempty"`
	URL             string   `json:"url,omitempty"`
	RequestedScopes []string `json:"requested_scopes"`
	PeerToken       string   `json:"peer_token,omitempty"`
	Version         string   `json:"version,omitempty"`
}

type Accepted struct {
	RequestID string `json:"request_id"`
	Status    State  `json:"status"`
}

type Status struct {
	Status State  `json:"status"`
	Token  string `json:"token,omitempty"`
}
