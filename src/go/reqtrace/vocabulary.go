package reqtrace

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// vocabularyJSON is the needs vocabulary: need types, the status ladder, status
// aliases, link types and the options every need carries
// (HMD_CLI_BARTLEBY_NERD007). vocabulary.json is the only place these values
// are written down. The hmd-tf-bartleby image renders documentation with it
// (from "reqtrace -vocabulary" of the release it pins) and reqtrace judges needs
// with it, so the two never disagree about what a status or a type is.
//
//go:embed vocabulary.json
var vocabularyJSON []byte

// NeedsVocabulary is the decoded vocabulary.json.
type NeedsVocabulary struct {
	// Version is raised on every change, so a needs.json rendered with one
	// vocabulary is never judged with another (see RenderedVocabularyFile).
	Version         int               `json:"version"`
	Types           []NeedType        `json:"types"`
	Statuses        []NeedStatus      `json:"statuses"`
	StatusAliases   map[string]string `json:"status_aliases"`
	LinkTypes       []LinkType        `json:"link_types"`
	RequiredOptions []string          `json:"required_options"`
}

// NeedType is a sphinx-needs need type: the directive, its title and the
// prefix of generated IDs. Presentation (colour, style) is not vocabulary and
// stays with each repository.
type NeedType struct {
	Directive string `json:"directive"`
	Title     string `json:"title"`
	Prefix    string `json:"prefix"`
}

// NeedStatus is one status. Statuses that are not Closing form the ladder, in
// the order the file lists them; the Closing ones end a need's life.
type NeedStatus struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Closing     bool   `json:"closing"`
}

// LinkType is a sphinx-needs link type: its option name and its outgoing and
// incoming labels.
type LinkType struct {
	Option   string `json:"option"`
	Outgoing string `json:"outgoing"`
	Incoming string `json:"incoming"`
}

// StageUnknown is the stage of a status that is neither a status nor an alias.
const StageUnknown = "unknown"

// legacyClosedStage is what needs_status_stages mapped retired statuses to
// before superseded was a status. It is read as superseded, with a notice.
const legacyClosedStage = "closed"

// Decoding at start-up makes a broken vocabulary.json fail every use of the
// package at once, rather than the first caller that happens to need it.
var _ = mustDecodeVocabulary(vocabularyJSON)

func mustDecodeVocabulary(data []byte) NeedsVocabulary {
	var v NeedsVocabulary
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		panic(fmt.Sprintf("reqtrace: embedded vocabulary.json is invalid: %v", err))
	}
	if v.Version < 1 || len(v.Types) == 0 || len(v.Statuses) == 0 {
		panic("reqtrace: embedded vocabulary.json has no version, types or statuses")
	}
	return v
}

// Vocabulary returns the shared needs vocabulary. The result is a copy; a
// caller may modify it freely.
func Vocabulary() NeedsVocabulary {
	return mustDecodeVocabulary(vocabularyJSON)
}

// VocabularyJSON returns vocabulary.json exactly as embedded, which is what
// "reqtrace -vocabulary" prints and what the hmd-tf-bartleby image renders
// with.
func VocabularyJSON() []byte {
	return bytes.Clone(vocabularyJSON)
}

// Stages returns the stages a status normalises to: the statuses in ladder
// order, then the closing statuses, then StageUnknown.
func (v NeedsVocabulary) Stages() []string {
	out := make([]string, 0, len(v.Statuses)+1)
	for _, s := range v.Statuses {
		out = append(out, s.Name)
	}
	return append(out, StageUnknown)
}

// isStatus reports whether name is one of the vocabulary's statuses.
func (v NeedsVocabulary) isStatus(name string) bool {
	for _, s := range v.Statuses {
		if s.Name == name {
			return true
		}
	}
	return false
}

// typeByDirective returns the shared type for a directive.
func (v NeedsVocabulary) typeByDirective(directive string) (NeedType, bool) {
	for _, t := range v.Types {
		if t.Directive == directive {
			return t, true
		}
	}
	return NeedType{}, false
}

// tracedTypes are the need types traceability is defined over: requirements
// and the specifications that refine them must each be verified by a test.
// This is the traceability rule, not part of the vocabulary; every traced type
// is a vocabulary type.
var tracedTypes = map[string]bool{"req": true, "spec": true}

// RepoVocabulary is the shared vocabulary as one repository extends it: the
// directives it parses (the shared types plus the repository's added types)
// and the status aliases it reads (the shared aliases plus the repository's
// needs_status_stages).
type RepoVocabulary struct {
	Shared NeedsVocabulary
	// Directives are the need directives this repository declares, shared
	// first, then the repository's own in the order its manifest gives them.
	Directives []string
	aliases    map[string]string
	// Notices are messages for standard error, such as a deprecation.
	Notices []string
}

// SharedRepoVocabulary is the vocabulary of a repository that extends nothing.
func SharedRepoVocabulary() RepoVocabulary {
	rv, err := repoVocabularyFrom(Vocabulary(), "", needsManifest{}, true)
	if err != nil {
		panic(err) // an empty manifest cannot conflict
	}
	return rv
}

// LoadRepoVocabulary reads the vocabulary extensions in a repository's
// meta-data/manifest.json. A repository without a manifest gets the shared
// vocabulary. A needs_status_stages entry that maps a shared status or a
// shared alias elsewhere, or maps to something that is not a status, is an
// error naming the manifest and the status.
func LoadRepoVocabulary(repoRoot string) (RepoVocabulary, error) {
	path := filepath.Join(repoRoot, "meta-data", "manifest.json")
	m, err := readNeedsManifest(path)
	if os.IsNotExist(err) {
		return SharedRepoVocabulary(), nil
	}
	if err != nil {
		return RepoVocabulary{}, err
	}
	return repoVocabularyFrom(Vocabulary(), path, m, true)
}

// Stage returns the stage a raw status normalises to: the status itself when
// it is one, the status an alias names, or StageUnknown.
func (rv RepoVocabulary) Stage(status string) string {
	key := normaliseStatus(status)
	if key == "" {
		return StageUnknown
	}
	if rv.Shared.isStatus(key) {
		return key
	}
	if target, ok := rv.aliases[key]; ok {
		return target
	}
	return StageUnknown
}

// hasDirective reports whether this repository declares a need directive.
func (rv RepoVocabulary) hasDirective(directive string) bool {
	for _, d := range rv.Directives {
		if d == directive {
			return true
		}
	}
	return false
}

// normaliseStatus lower-cases a status and treats runs of spaces, hyphens and
// underscores as one underscore, so "In Progress" and "in-progress" match
// in_progress.
func normaliseStatus(s string) string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return r == ' ' || r == '\t' || r == '-' || r == '_'
	})
	return strings.Join(fields, "_")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// RenderedVocabularyFile is the vocabulary a bartleby build writes beside
// needs.json: the vocabulary the needs were rendered with.
const RenderedVocabularyFile = "needs_vocabulary.json"

// CheckRenderedVocabulary refuses a needs.json rendered with a vocabulary
// version other than this module's, or with none recorded beside it, so the
// renderer and the checker never judge needs with different vocabularies.
func CheckRenderedVocabulary(needsPath string) error {
	ours := Vocabulary().Version
	path := filepath.Join(filepath.Dir(needsPath), RenderedVocabularyFile)

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return fmt.Errorf("%s has no %s beside it: it was rendered by an hmd-tf-bartleby image that predates the shared needs vocabulary, and this reqtrace has vocabulary version %d; rebuild the docs with an hmd-tf-bartleby image that renders version %d",
			needsPath, RenderedVocabularyFile, ours, ours)
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	var rendered struct {
		Version *int `json:"version"`
	}
	if err := json.Unmarshal(data, &rendered); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if rendered.Version == nil {
		return fmt.Errorf("%s has no \"version\"", path)
	}
	switch theirs := *rendered.Version; {
	case theirs < ours:
		return fmt.Errorf("%s was rendered with needs vocabulary version %d, but this reqtrace has version %d: update the hmd-tf-bartleby image and rebuild the docs",
			needsPath, theirs, ours)
	case theirs > ours:
		return fmt.Errorf("%s was rendered with needs vocabulary version %d, but this reqtrace has version %d: update reqtrace",
			needsPath, theirs, ours)
	}
	return nil
}
