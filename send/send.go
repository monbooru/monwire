// Package send is what it takes to send something to monloader and follow
// it; words.json holds its words for monsender.
package send

import "time"

type Outcome string

const (
	OutcomeCreated            Outcome = "created"
	OutcomeDuplicate          Outcome = "duplicate"
	OutcomeEnriched           Outcome = "enriched"
	OutcomeMatched            Outcome = "matched"
	OutcomeReplaced           Outcome = "replaced"
	OutcomeSkippedArchive     Outcome = "skipped_archive"
	OutcomeSkippedUnsupported Outcome = "skipped_unsupported"
	OutcomeSkippedBlacklist   Outcome = "skipped_blacklist"
	OutcomeFailed             Outcome = "failed"
)

// The error_code of a job or an item, beside monwire.CodeFileTooLarge.
const (
	CodeDownloadFailed      = "download_failed"
	CodeUnsupportedURL      = "unsupported_url"
	CodeAuthRequired        = "auth_required"
	CodeBlocked             = "blocked"
	CodeRateLimited         = "rate_limited"
	CodeNetworkUnreachable  = "network_unreachable"
	CodeMonbooruUnreachable = "monbooru_unreachable"
	CodeMonbooruRejected    = "monbooru_rejected"
	CodeHashMismatch        = "hash_mismatch"
	CodeAlreadyExists       = "already_exists"
	CodeWrongType           = "wrong_type"
	CodeMappingFailed       = "mapping_failed"
	CodeCanceled            = "canceled"
	CodeHashNotFound        = "hash_not_found"
	CodePTRUnavailable      = "ptr_unavailable"
	CodePTRAccountRequired  = "ptr_account_required"
	CodePTRBanned           = "ptr_banned"
	CodePTRSyncing          = "ptr_syncing"
)

// Why monloader refuses a send outright, beside monwire.CodeAPIDisabled
// and monwire.CodeSetupRequired, which any app answers.
const (
	CodeMonbooruUnconfigured = "monbooru_unconfigured"
	CodeMonbooruPaused       = "monbooru_paused"
)

const CodeFolderNotFound = "folder_not_found"

type JobState string

const (
	JobQueued      JobState = "queued"
	JobRunning     JobState = "running"
	JobSucceeded   JobState = "succeeded"
	JobPartial     JobState = "partial"
	JobFailed      JobState = "failed"
	JobCanceled    JobState = "canceled"
	JobInterrupted JobState = "interrupted"
)

type ItemStatus string

const (
	ItemPending    ItemStatus = "pending"
	ItemDownloaded ItemStatus = "downloaded"
	ItemUploaded   ItemStatus = "uploaded"
	ItemDone       ItemStatus = "done"
	ItemSkipped    ItemStatus = "skipped"
	ItemFailed     ItemStatus = "failed"
)

type Summary struct {
	Created   int `json:"created"`
	Duplicate int `json:"duplicate"`
	Enriched  int `json:"enriched,omitempty"`
	Replaced  int `json:"replaced,omitempty"`
	Skipped   int `json:"skipped"`
	// The archive half of Skipped, so a row can offer a force download
	// without its items.
	Archived int `json:"archived,omitempty"`
	// The rule half of Skipped: a row offers no force download for these,
	// since the archive never held them.
	Blacklisted int `json:"blacklisted,omitempty"`
	Failed      int `json:"failed"`
	Matched     int `json:"matched,omitempty"`
	Canceled    int `json:"canceled,omitempty"`
	Total       int `json:"total"`
}

type Item struct {
	PostID      string     `json:"post_id"`
	Num         int        `json:"num"`
	URL         string     `json:"url,omitempty"`
	Status      ItemStatus `json:"status"`
	Outcome     Outcome    `json:"outcome,omitempty"`
	MonbooruID  int64      `json:"monbooru_id,omitempty"`
	SHA256      string     `json:"sha256,omitempty"`
	TagWarnings []string   `json:"tag_warnings,omitempty"`
	MergeNote   string     `json:"merge_note,omitempty"`
	TagsSent    int        `json:"tags_sent,omitempty"`
	// Pre-phrased: what never reached the image, and why.
	Held      []string `json:"held_tags,omitempty"`
	ErrorCode string   `json:"error_code,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// Job is a job as monloader answers it. Items is null in a page of jobs.
type Job struct {
	Gallery    string    `json:"gallery"`
	Folder     string    `json:"folder,omitempty"`
	MaxItems   int       `json:"max_items,omitempty"`
	PageURL    string    `json:"page_url,omitempty"`
	Tags       []string  `json:"tags,omitempty"`
	Commentary string    `json:"commentary,omitempty"`
	Source     string    `json:"source,omitempty"`
	Via        string    `json:"via,omitempty"`
	Root       int64     `json:"root,omitempty"`
	Site       string    `json:"site"`
	Force      bool      `json:"force,omitempty"`
	Kind       string    `json:"kind,omitempty"`
	ImageID    int64     `json:"image_id,omitempty"`
	Backend    string    `json:"backend,omitempty"`
	MD5        string    `json:"md5,omitempty"`
	SHA256     string    `json:"sha256,omitempty"`
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	Status     JobState  `json:"status"`
	Summary    Summary   `json:"summary"`
	Note       string    `json:"note,omitempty"`
	Capped     bool      `json:"capped,omitempty"`
	Cap        int       `json:"cap,omitempty"`
	ErrorCode  string    `json:"error_code,omitempty"`
	Error      string    `json:"error,omitempty"`
	Items      []Item    `json:"items"`
	CreatedAt  time.Time `json:"created_at"`
	StartedAt  time.Time `json:"started_at,omitzero"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
}

type Jobs struct {
	Jobs   []Job `json:"jobs"`
	Limit  int   `json:"limit"`
	Page   int   `json:"page"`
	Paused bool  `json:"paused"`
	Total  int   `json:"total"`
}

type JobAccepted struct {
	JobID int64 `json:"job_id"`
}

type Enqueue struct {
	URL     string          `json:"url"`
	Options *EnqueueOptions `json:"options"`
}

type EnqueueOptions struct {
	Gallery    string   `json:"gallery"`
	Folder     string   `json:"folder"`
	MaxItems   int      `json:"max_items"`
	PageURL    string   `json:"page_url"`
	Tags       []string `json:"tags"`
	Commentary string   `json:"commentary"`
	Source     string   `json:"source"`
	Via        string   `json:"via"`
}

type Site struct {
	Category      string   `json:"category"`
	Subcategory   string   `json:"subcategory"`
	Name          string   `json:"name,omitempty"`
	Example       string   `json:"example"`
	Hosts         []string `json:"hosts,omitempty"`
	Kind          string   `json:"kind"`
	Curated       bool     `json:"curated"`
	Configured    bool     `json:"configured"`
	CustomProfile bool     `json:"custom_profile"`
	Auth          string   `json:"auth,omitempty"`
}

type Sites struct {
	Sites []Site `json:"sites"`
	Total int    `json:"total"`
}

type Gallery struct {
	Name   string `json:"name"`
	Images int    `json:"images"`
	Tags   int    `json:"tags"`
	Active bool   `json:"active"`
}

type Galleries struct {
	Galleries []Gallery `json:"galleries"`
}

// One folder of a listing. Images counts every subfolder's too, and a
// folder holding only subfolders is still listed; Folders is how many
// subfolders it has, so 0 is a leaf.
type Folder struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Images  int    `json:"images"`
	Folders int    `json:"folders"`
}

// A folder listing is one level a page at a time: a {hash:4} layout holds
// tens of thousands of folders.
const (
	FolderPageSize    = 500
	FolderSearchLimit = 10
	FolderSearchMax   = 100
)

// One page of a folder's subfolders, as monbooru pages them.
type FolderPage struct {
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
	Total   int      `json:"total"`
	Results []Folder `json:"results"`
}

type FolderSearch struct {
	Results []Folder `json:"results"`
}

type SiteDefault struct {
	Name    string `json:"name"`
	Gallery string `json:"gallery"`
	Folder  string `json:"folder"`
}

// Site is there only when the URL asked about was given.
type Defaults struct {
	Folder  string        `json:"folder"`
	Gallery string        `json:"gallery"`
	Site    *string       `json:"site,omitempty"`
	Sites   []SiteDefault `json:"sites"`
}
