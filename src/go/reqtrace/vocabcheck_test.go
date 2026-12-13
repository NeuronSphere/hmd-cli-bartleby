package reqtrace

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeWorkspaceRepo writes a repository whose one manifest root carries
// config, and a document using status.
func writeWorkspaceRepo(t *testing.T, workspace, name string, config map[string]any, status string) {
	t.Helper()
	manifest := map[string]any{
		"name":     name,
		"bartleby": map[string]any{"roots": map[string]any{"index": map[string]any{"config": config}}},
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(workspace, name, "meta-data", "manifest.json"), string(data))
	write(t, filepath.Join(workspace, name, "docs", "index.rst"), `
.. req:: A requirement
    :id: R_001
    :status: `+status+`
`)
}

// Requirements: HMD_CLI_BARTLEBY_NERD007_SPEC008
func TestVocabularyCheckClassifiesEntries(t *testing.T) {
	v := Vocabulary()
	shared := v.Types[0]
	var statusNames []any
	for _, s := range v.Statuses {
		statusNames = append(statusNames, map[string]any{"name": s.Name, "description": s.Description})
	}

	workspace := t.TempDir()
	// A copy of the shared vocabulary, with presentation of its own.
	writeWorkspaceRepo(t, workspace, "repo-copy", map[string]any{
		"needs_types": []any{map[string]any{
			"directive": shared.Directive, "title": shared.Title, "prefix": shared.Prefix, "color": "#BFD8D2",
		}},
		"needs_statuses":      statusNames,
		"needs_status_stages": map[string]any{"accepted": "approved"},
		"needs_id_regex":      "^[A-Z0-9_]+$",
	}, "wip")
	// Additions only.
	writeWorkspaceRepo(t, workspace, "repo-extension", map[string]any{
		"needs_types":         []any{map[string]any{"directive": "nep", "title": "NEP", "prefix": "NEP_"}},
		"needs_extra_options": []any{"owner"},
		"needs_status_stages": map[string]any{"signed_off": "approved"},
	}, "signed_off")
	// A redefinition of a shared type, and a status list that is not the shared one.
	writeWorkspaceRepo(t, workspace, "repo-conflict", map[string]any{
		"needs_types": []any{map[string]any{
			"directive": shared.Directive, "title": "Something Else", "prefix": shared.Prefix,
		}},
		"needs_statuses": []any{map[string]any{"name": "draft"}, map[string]any{"name": "wip"}},
	}, "approved")
	// Not a repository: ignored.
	if err := os.MkdirAll(filepath.Join(workspace, "not-a-repo"), 0o755); err != nil {
		t.Fatal(err)
	}

	report, err := CheckVocabulary(workspace)
	if err != nil {
		t.Fatalf("CheckVocabulary: %v", err)
	}

	got := map[string]VocabularyClass{}
	unknown := map[string][]string{}
	for _, repo := range report.Repos {
		for _, e := range repo.Entries {
			got[repo.Repo+" "+e.Root+" "+e.Setting+" "+e.Key] = e.Class
		}
		unknown[repo.Repo] = repo.UnknownStatuses
	}

	for key, want := range map[string]VocabularyClass{
		"repo-copy index needs_types " + shared.Directive:     ClassCopy,
		"repo-copy index needs_statuses draft":                ClassCopy,
		"repo-copy index needs_status_stages accepted":        ClassCopy,
		"repo-extension index needs_types nep":                ClassExtension,
		"repo-extension index needs_extra_options owner":      ClassExtension,
		"repo-extension index needs_status_stages signed_off": ClassExtension,
		"repo-conflict index needs_types " + shared.Directive: ClassConflict,
		"repo-conflict index needs_statuses wip":              ClassConflict,
	} {
		if got[key] != want {
			t.Errorf("%s = %q, want %q", key, got[key], want)
		}
	}
	if _, ok := got["repo-copy index needs_id_regex ^[A-Z0-9_]+$"]; ok {
		t.Error("needs_id_regex is the repository's, not vocabulary; it must not be classified")
	}
	if len(report.Repos) != 3 {
		t.Errorf("repos = %d, want 3 (not-a-repo has no manifest)", len(report.Repos))
	}

	// Statuses in use that are neither statuses nor aliases, the repository's
	// own aliases included.
	if want := []string{"wip"}; strings.Join(unknown["repo-copy"], ",") != strings.Join(want, ",") {
		t.Errorf("repo-copy unknown statuses = %v, want %v", unknown["repo-copy"], want)
	}
	if len(unknown["repo-extension"]) != 0 || len(unknown["repo-conflict"]) != 0 {
		t.Errorf("unknown statuses = %v", unknown)
	}

	// Non-zero only on a conflict.
	var out bytes.Buffer
	err = Run(RunOptions{VocabularyCheck: workspace, Out: &out, Err: &bytes.Buffer{}})
	if err == nil {
		t.Error("a conflict must fail -vocabulary-check")
	}
	for _, want := range []string{"repo-conflict", "conflict", "repo-copy", "copy", "extension", `"wip"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report does not mention %q:\n%s", want, out.String())
		}
	}

	if err := os.RemoveAll(filepath.Join(workspace, "repo-conflict")); err != nil {
		t.Fatal(err)
	}
	if err := Run(RunOptions{VocabularyCheck: workspace, Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}); err != nil {
		t.Errorf("copies, extensions and unknown statuses alone must not fail: %v", err)
	}
}
