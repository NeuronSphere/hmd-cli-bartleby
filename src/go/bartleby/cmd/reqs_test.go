package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neuronsphere/hmd-cli-bartleby/src/go/reqtrace"
)

// writeReqsFixture builds the smallest repository reqtrace will accept: a name
// to derive the ID scheme from, one requirement, and one test that covers it.
func writeReqsFixture(t *testing.T, extraRequirement string) string {
	t.Helper()
	root := t.TempDir()

	write := func(rel, content string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("meta-data/manifest.json", `{"name": "hmd-cli-bartleby"}`)
	write("docs/requirements/selection.rst", `Selection
=========

.. req:: Do the thing
    :id: HMD_CLI_BARTLEBY_REQ_SEL_001
    :status: implemented

    The CLI shall do the thing.
`+extraRequirement)
	write("src/go/thing/thing_test.go", `package thing

import "testing"

// Requirements: REQ_SEL_001
func TestTheThing(t *testing.T) {}
`)

	return root
}

// runReqs drives the reqs command and returns its output and error.
func runReqs(t *testing.T, opts reqsOptions) (string, error) {
	t.Helper()

	restore := reqsOpts
	reqsOpts = opts
	t.Cleanup(func() { reqsOpts = restore })

	var out strings.Builder
	reqsCmd.SetOut(&out)
	reqsCmd.SetErr(&out)
	t.Cleanup(func() {
		reqsCmd.SetOut(nil)
		reqsCmd.SetErr(nil)
	})

	err := reqsCmd.RunE(reqsCmd, nil)
	return out.String(), err
}

// Requirements: REQ_TRACE_010
func TestReqsGeneratesTheMatrix(t *testing.T) {
	root := writeReqsFixture(t, "")

	output, err := runReqs(t, reqsOptions{repo: root})
	if err != nil {
		t.Fatalf("bartleby reqs: %v\n%s", err, output)
	}

	generated := filepath.Join(root, "docs", "requirements", "traceability.rst")
	if _, err := os.Stat(generated); err != nil {
		t.Fatalf("traceability.rst was not written: %v", err)
	}
	if !strings.Contains(output, "traceability.rst") {
		t.Errorf("output does not name what it wrote:\n%s", output)
	}

	// Then the check passes against what was just written.
	output, err = runReqs(t, reqsOptions{repo: root, check: true})
	if err != nil {
		t.Fatalf("bartleby reqs --check: %v\n%s", err, output)
	}
	if !strings.Contains(output, "traceability ok") {
		t.Errorf("check did not report success:\n%s", output)
	}
}

// Requirements: REQ_TRACE_010
func TestReqsCheckFailsOnAGap(t *testing.T) {
	// Proves the command is really running the tool rather than reporting
	// success: a requirement nothing covers has to fail here.
	root := writeReqsFixture(t, `
.. req:: Do the other thing
    :id: HMD_CLI_BARTLEBY_REQ_SEL_002
    :status: implemented

    The CLI shall do the other thing.
`)

	if _, err := runReqs(t, reqsOptions{repo: root}); err == nil {
		t.Fatal("generating with an uncovered requirement should still report the gap")
	}

	output, err := runReqs(t, reqsOptions{repo: root, check: true})
	if err == nil {
		t.Fatal("bartleby reqs --check should fail when a requirement has no test")
	}
	if !strings.Contains(output, "HMD_CLI_BARTLEBY_REQ_SEL_002") {
		t.Errorf("output does not name the uncovered requirement:\n%s", output)
	}
}

// Requirements: REQ_TRACE_010
func TestReqsQuietPrintsNothingOnSuccess(t *testing.T) {
	root := writeReqsFixture(t, "")

	if _, err := runReqs(t, reqsOptions{repo: root}); err != nil {
		t.Fatalf("generate: %v", err)
	}

	output, err := runReqs(t, reqsOptions{repo: root, check: true, quiet: true})
	if err != nil {
		t.Fatalf("quiet check: %v", err)
	}
	if strings.TrimSpace(output) != "" {
		t.Errorf("--quiet printed:\n%s", output)
	}
}

// Requirements: REQ_VERIFY_005
func TestReqsVerifyIsTheSameToolAsReqtraceVerify(t *testing.T) {
	root := writeReqsFixture(t, "")
	fixture := func(name string) string {
		path, err := filepath.Abs(filepath.Join("..", "..", "reqtrace", "testdata", "verify", name))
		if err != nil {
			t.Fatal(err)
		}
		return path
	}

	output, err := runReqs(t, reqsOptions{
		repo:    root,
		verify:  true,
		needs:   renderedNeeds(t),
		results: []string{"python=" + fixture("python-output.xml")},
		out:     "-",
	})
	if err != nil {
		t.Fatalf("bartleby reqs --verify: %v\n%s", err, output)
	}
	if !strings.Contains(output, "python: 3 pass, 1 exempt; baseline 2/2 passed, new 1/1 passed") {
		t.Errorf("output:\n%s", output)
	}

	if _, err := runReqs(t, reqsOptions{
		repo:    root,
		verify:  true,
		needs:   renderedNeeds(t),
		results: []string{"go=" + fixture("go-output.xml")},
		out:     "-",
	}); err == nil {
		t.Error("a failing requirement must fail bartleby reqs --verify")
	}
}

// Requirements: REQ_VERIFY_008
func TestReqsVerifyReadsBenderRunFolders(t *testing.T) {
	root := writeReqsFixture(t, "")
	fixture := func(name string) string {
		path, err := filepath.Abs(filepath.Join("..", "..", "reqtrace", "testdata", "verify", name))
		if err != nil {
			t.Fatal(err)
		}
		return path
	}

	// Each label's latest run: python's later run passes everything, go-0.1 fails.
	output, err := runReqs(t, reqsOptions{
		repo:   root,
		verify: true,
		needs:  renderedNeeds(t),
		runs:   []string{fixture("runs")},
		out:    "-",
	})
	if err == nil {
		t.Fatalf("go-0.1 fails a requirement, so --runs must fail:\n%s", output)
	}
	for _, want := range []string{"python: 3 pass, 1 exempt", "go-0.1: "} {
		if !strings.Contains(output, want) {
			t.Errorf("output lacks %q:\n%s", want, output)
		}
	}

	// --all-runs: every run is its own column.
	output, _ = runReqs(t, reqsOptions{
		repo:    root,
		verify:  true,
		needs:   renderedNeeds(t),
		runs:    []string{fixture("runs")},
		allRuns: true,
		out:     "-",
	})
	if !strings.Contains(output, "python 2026-10-26T090000Z: ") || !strings.Contains(output, "python 2026-10-26T100000Z: ") {
		t.Errorf("--all-runs output:\n%s", output)
	}
}

// renderedNeeds stages the needs.json fixture with the needs_vocabulary.json a
// render beside it leaves, as reqtrace -verify requires.
func renderedNeeds(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "reqtrace", "testdata", "verify", "needs.json"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "needs.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, reqtrace.RenderedVocabularyFile), reqtrace.VocabularyJSON(), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "needs.json")
}

// Requirements: HMD_CLI_BARTLEBY_NERD007_SPEC001
func TestReqsVocabularyPrintsTheSharedVocabulary(t *testing.T) {
	output, err := runReqs(t, reqsOptions{vocabulary: true})
	if err != nil {
		t.Fatalf("bartleby reqs --vocabulary: %v", err)
	}
	if output != string(reqtrace.VocabularyJSON()) {
		t.Errorf("bartleby reqs --vocabulary must print reqtrace's vocabulary.json unchanged, got:\n%s", output)
	}
}
