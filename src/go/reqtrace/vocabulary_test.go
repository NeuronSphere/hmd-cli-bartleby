package reqtrace

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The expected values below restate HMD_CLI_BARTLEBY_NERD007_SPEC001 so that a
// change to vocabulary.json is a deliberate, reviewed change to the spec. They
// are the test's oracle, not a second definition: no code reads them.
//
// Requirements: HMD_CLI_BARTLEBY_NERD007_SPEC001
func TestVocabularyContent(t *testing.T) {
	v := Vocabulary()

	if v.Version < 1 {
		t.Errorf("version = %d, want a positive integer", v.Version)
	}

	type typ struct{ directive, title, prefix string }
	wantTypes := []typ{
		{"req", "Requirement", "R_"},
		{"spec", "Specification", "S_"},
		{"impl", "Implementation", "I_"},
		{"test", "Test Case", "T_"},
		{"question", "Open Question", "Q_"},
		{"decision", "Decision", "D_"},
		{"feature", "Feature", "F_"},
		{"initiative", "Initiative", "INIT_"},
		{"project", "Project", "PROJ_"},
		{"bug", "Bug", "B_"},
	}
	var gotTypes []typ
	for _, ty := range v.Types {
		gotTypes = append(gotTypes, typ{ty.Directive, ty.Title, ty.Prefix})
	}
	if !reflect.DeepEqual(gotTypes, wantTypes) {
		t.Errorf("types = %v\nwant %v", gotTypes, wantTypes)
	}

	var ladder, closing []string
	for _, s := range v.Statuses {
		if s.Closing {
			closing = append(closing, s.Name)
		} else {
			if len(closing) > 0 {
				t.Errorf("ladder status %q comes after a closing status", s.Name)
			}
			ladder = append(ladder, s.Name)
		}
	}
	if want := []string{"draft", "proposed", "approved", "in_progress", "implemented"}; !reflect.DeepEqual(ladder, want) {
		t.Errorf("ladder = %v, want %v", ladder, want)
	}
	if want := []string{"deferred", "superseded"}; !reflect.DeepEqual(closing, want) {
		t.Errorf("closing statuses = %v, want %v", closing, want)
	}

	statuses := map[string]bool{}
	for _, s := range v.Statuses {
		statuses[s.Name] = true
	}
	for alias, target := range v.StatusAliases {
		if statuses[alias] {
			t.Errorf("alias %q is also a status", alias)
		}
		if !statuses[target] {
			t.Errorf("alias %q maps to %q, which is not a status", alias, target)
		}
	}
	for alias, want := range map[string]string{
		"accepted": "approved", "done": "implemented", "withdrawn": "superseded", "rejected": "superseded",
	} {
		if got := v.StatusAliases[alias]; got != want {
			t.Errorf("alias %q -> %q, want %q", alias, got, want)
		}
	}

	if len(v.LinkTypes) != 0 {
		t.Errorf("link_types = %v, want empty until HMD_CLI_BARTLEBY_NERD007_SPEC002", v.LinkTypes)
	}
	if want := []string{"id", "status"}; !reflect.DeepEqual(v.RequiredOptions, want) {
		t.Errorf("required_options = %v, want %v", v.RequiredOptions, want)
	}

	// reqtrace -vocabulary prints the file itself, as JSON.
	var out bytes.Buffer
	if err := Run(RunOptions{Vocabulary: true, Out: &out}); err != nil {
		t.Fatalf("Run -vocabulary: %v", err)
	}
	if !bytes.Equal(out.Bytes(), VocabularyJSON()) {
		t.Error("-vocabulary must print the embedded vocabulary.json unchanged")
	}
	var printed NeedsVocabulary
	if err := json.Unmarshal(out.Bytes(), &printed); err != nil {
		t.Fatalf("-vocabulary output is not JSON: %v", err)
	}
	if !reflect.DeepEqual(printed, v) {
		t.Error("-vocabulary output does not decode to Vocabulary()")
	}
}

// Requirements: HMD_CLI_BARTLEBY_NERD007_SPEC006
func TestApprovedIsAStage(t *testing.T) {
	if got, want := Vocabulary().Stages(), []string{
		"draft", "proposed", "approved", "in_progress", "implemented", "deferred", "superseded", StageUnknown,
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("stages = %v, want %v", got, want)
	}

	root := t.TempDir()
	// The repository adds a type of its own; it must add to the shared
	// directives, not replace them.
	write(t, filepath.Join(root, "meta-data", "manifest.json"), `{
  "name": "hmd-cli-bartleby",
  "bartleby": {"roots": {"index": {"config": {
    "needs_types": [{"directive": "nep", "title": "NEP", "prefix": "NEP_"}]
  }}}}
}`)
	write(t, filepath.Join(root, "docs", "requirements", "sample.rst"), `
.. req:: Approved
    :id: HMD_CLI_BARTLEBY_REQ_A_001
    :status: approved

.. req:: Accepted
    :id: HMD_CLI_BARTLEBY_REQ_A_002
    :status: accepted

.. req:: Withdrawn
    :id: HMD_CLI_BARTLEBY_REQ_A_003
    :status: Withdrawn

.. spec:: Rejected
    :id: HMD_CLI_BARTLEBY_REQ_A_003_SPEC001
    :links: HMD_CLI_BARTLEBY_REQ_A_003
    :status: rejected

.. req:: Superseded
    :id: HMD_CLI_BARTLEBY_REQ_A_004
    :status: superseded

.. req:: In progress, spelt loosely
    :id: HMD_CLI_BARTLEBY_REQ_A_005
    :status: In Progress

.. req:: Something no ladder holds
    :id: HMD_CLI_BARTLEBY_REQ_A_006
    :status: bogus

.. question:: A shared type
    :id: HMD_CLI_BARTLEBY_Q_001
    :status: proposed

.. nep:: A repository's own type
    :id: HMD_CLI_BARTLEBY_NEP_001
    :status: done
`)

	model, err := Load(DefaultLayout(root))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	stages := map[string][2]string{}
	for _, r := range append(append([]Requirement{}, model.Requirements...), model.Needs...) {
		stages[r.ID] = [2]string{r.Status, r.Stage}
	}
	for id, want := range map[string][2]string{
		"HMD_CLI_BARTLEBY_REQ_A_001":         {"approved", "approved"},
		"HMD_CLI_BARTLEBY_REQ_A_002":         {"accepted", "approved"},
		"HMD_CLI_BARTLEBY_REQ_A_003":         {"Withdrawn", "superseded"},
		"HMD_CLI_BARTLEBY_REQ_A_003_SPEC001": {"rejected", "superseded"},
		"HMD_CLI_BARTLEBY_REQ_A_004":         {"superseded", "superseded"},
		"HMD_CLI_BARTLEBY_REQ_A_005":         {"In Progress", "in_progress"},
		"HMD_CLI_BARTLEBY_REQ_A_006":         {"bogus", StageUnknown},
		"HMD_CLI_BARTLEBY_Q_001":             {"proposed", "proposed"},
		"HMD_CLI_BARTLEBY_NEP_001":           {"done", "implemented"},
	} {
		if got, ok := stages[id]; !ok {
			t.Errorf("%s was not parsed", id)
		} else if got != want {
			t.Errorf("%s: (status, stage) = %v, want %v", id, got, want)
		}
	}

	// Only req and spec items are traced; the other needs are parsed and
	// staged but are not requirements to cover.
	for _, r := range model.Requirements {
		if r.Type != "req" && r.Type != "spec" {
			t.Errorf("%s (%s) must not be a traced requirement", r.ID, r.Type)
		}
	}
}

// Requirements: HMD_CLI_BARTLEBY_NERD007_SPEC006
func TestRepoStatusAliasConflictFails(t *testing.T) {
	manifest := func(stages string) string {
		root := t.TempDir()
		write(t, filepath.Join(root, "meta-data", "manifest.json"), `{
  "name": "hmd-sample",
  "bartleby": {"roots": {"index": {"config": {"needs_status_stages": `+stages+`}}}}
}`)
		return root
	}

	for _, tc := range []struct{ name, stages, status string }{
		{"shared alias mapped elsewhere", `{"accepted": "proposed"}`, "accepted"},
		{"shared status mapped elsewhere", `{"draft": "implemented"}`, "draft"},
		{"alias to a status that does not exist", `{"signed_off": "blessed"}`, "signed_off"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := manifest(tc.stages)
			_, err := LoadRepoVocabulary(root)
			if err == nil {
				t.Fatal("want an error")
			}
			path := filepath.Join(root, "meta-data", "manifest.json")
			if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), `"`+tc.status+`"`) {
				t.Errorf("error %q must name the manifest %s and the status %q", err, path, tc.status)
			}
			// Run fails with it too, so -check cannot pass over it.
			if rerr := Run(RunOptions{Repo: root, Quiet: true, Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}); rerr == nil ||
				!strings.Contains(rerr.Error(), tc.status) {
				t.Errorf("Run error = %v, want the alias conflict", rerr)
			}
		})
	}

	// Adding an alias to an existing status, and repeating a shared alias
	// unchanged, are allowed. "closed" is read as superseded, with one
	// deprecation notice per repository however many roots use it.
	root := t.TempDir()
	write(t, filepath.Join(root, "meta-data", "manifest.json"), `{
  "name": "hmd-sample",
  "bartleby": {"roots": {
    "index": {"config": {"needs_status_stages": {"signed_off": "approved", "accepted": "approved", "parked": "closed"}}},
    "other": {"config": {"needs_status_stages": {"shelved": "closed"}}}
  }}
}`)
	rv, err := LoadRepoVocabulary(root)
	if err != nil {
		t.Fatalf("LoadRepoVocabulary: %v", err)
	}
	for status, want := range map[string]string{
		"signed_off": "approved", "accepted": "approved", "parked": "superseded", "shelved": "superseded",
	} {
		if got := rv.Stage(status); got != want {
			t.Errorf("Stage(%q) = %q, want %q", status, got, want)
		}
	}
	if len(rv.Notices) != 1 || !strings.Contains(rv.Notices[0], "closed") || !strings.Contains(rv.Notices[0], "superseded") {
		t.Errorf("notices = %q, want one deprecation notice for closed", rv.Notices)
	}
}
