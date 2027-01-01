package send

import (
	"bytes"
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monbooru/monwire"
	"github.com/monbooru/monwire/booru"
	"github.com/monbooru/monwire/pair"
)

var update = flag.Bool("update", false, "write words.json")

type words struct {
	ErrorCodes     []string `json:"error_codes"`
	Refusals       []string `json:"refusals"`
	FolderRefusals []string `json:"folder_refusals"`
	Outcomes       []string `json:"outcomes"`
	JobStates      []string `json:"job_states"`
	ItemStates     []string `json:"item_states"`

	App         string   `json:"app"`
	Scopes      []string `json:"scopes"`
	PairPaths   []string `json:"pair_paths"`
	PairStates  []string `json:"pair_states"`
	IngestFiles []string `json:"ingest_files"`
}

func wordsOf[T ~string](ws ...T) []string {
	out := make([]string, len(ws))
	for i, w := range ws {
		out[i] = string(w)
	}
	return out
}

func theWords() words {
	return words{
		ErrorCodes: []string{
			CodeDownloadFailed, CodeUnsupportedURL, CodeAuthRequired, CodeBlocked, CodeRateLimited,
			CodeNetworkUnreachable, monwire.CodeFileTooLarge, CodeMonbooruUnreachable, CodeMonbooruRejected,
			CodeHashMismatch, CodeAlreadyExists, CodeWrongType, CodeMappingFailed, CodeCanceled,
			CodeHashNotFound, CodePTRUnavailable, CodePTRAccountRequired, CodePTRBanned, CodePTRSyncing,
		},
		Refusals:       []string{CodeMonbooruUnconfigured, CodeMonbooruPaused, monwire.CodeAPIDisabled, monwire.CodeSetupRequired},
		FolderRefusals: []string{CodeFolderNotFound},
		Outcomes: wordsOf(
			OutcomeCreated, OutcomeDuplicate, OutcomeEnriched, OutcomeMatched, OutcomeReplaced,
			OutcomeSkippedArchive, OutcomeSkippedUnsupported, OutcomeSkippedBlacklist, OutcomeFailed,
		),
		JobStates:  wordsOf(JobQueued, JobRunning, JobSucceeded, JobPartial, JobFailed, JobCanceled, JobInterrupted),
		ItemStates: wordsOf(ItemPending, ItemDownloaded, ItemUploaded, ItemDone, ItemSkipped, ItemFailed),

		App:         monwire.AppMonsender,
		Scopes:      []string{monwire.ScopeRead, monwire.ScopeWrite},
		PairPaths:   []string{pair.PathRequest, pair.PathStatus, pair.PathRemove},
		PairStates:  wordsOf(pair.Pending, pair.Approved, pair.Denied),
		IngestFiles: booru.IngestExtensions,
	}
}

func TestWordsFileIsCurrent(t *testing.T) {
	want, err := json.MarshalIndent(theWords(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if *update {
		if err := os.WriteFile("words.json", want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile("words.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("words.json is behind the Go words: make words")
	}
}

func TestWordsHoldEveryWordOfThePackage(t *testing.T) {
	w := theWords()
	held := slices.Concat(w.ErrorCodes, w.Refusals, w.FolderRefusals, w.Outcomes, w.JobStates, w.ItemStates)
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.CONST {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				for i, name := range v.Names {
					typed := v.Type != nil
					if !typed && !strings.HasPrefix(name.Name, "Code") && !strings.HasPrefix(name.Name, "Outcome") && !strings.HasPrefix(name.Name, "Job") {
						continue
					}
					lit, ok := v.Values[i].(*ast.BasicLit)
					if !ok {
						t.Errorf("%s is no string", name.Name)
						continue
					}
					word, _ := strconv.Unquote(lit.Value)
					if !slices.Contains(held, word) {
						t.Errorf("%s (%q) is not in words.json", name.Name, word)
					}
				}
			}
		}
	}
}
