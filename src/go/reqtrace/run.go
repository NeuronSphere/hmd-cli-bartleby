package reqtrace

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// RunOptions drives one generate-or-check pass.
type RunOptions struct {
	// Check reports problems and staleness instead of writing, and fails on
	// either.
	Check bool
	// Repo is the repository root. Empty means walk up from the working
	// directory.
	Repo string
	// Quiet suppresses the success summary.
	Quiet bool
	// IncludeProposals also scans docs/proposals — where NERD documents live —
	// for req/spec items, in addition to docs/requirements. Off by default: a
	// repository opts in once it is ready to be judged against its NERDs too,
	// rather than this silently failing an existing "-check" the first time a
	// repository happens to have an uncovered NERD proposal.
	IncludeProposals bool
	// Verify, when set, joins a needs.json export with test results instead of
	// generating or checking the traceability matrix. See verify.go.
	Verify *VerifyOptions
	// Vocabulary prints the shared needs vocabulary (vocabulary.json) and
	// does nothing else.
	Vocabulary bool
	// VocabularyCheck, when set, is a workspace (a repository, or a directory
	// of repositories) whose manifests' needs_* entries are classified against
	// the shared vocabulary. It fails only on a conflict. See vocabcheck.go.
	VocabularyCheck string
	// JSON prints the vocabulary check as JSON. (-verify has its own.)
	JSON bool
	// Out receives the summary, Err the problems. Nil means stdout and stderr.
	Out, Err io.Writer
}

// Run generates the traceability matrix, or checks it.
//
// This is the whole of what the command line does, so that the standalone
// `reqtrace` binary and `bartleby reqs` cannot drift apart: they are two
// front doors onto this function.
func Run(o RunOptions) error {
	out, errOut := o.Out, o.Err
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}

	if o.Vocabulary {
		_, err := out.Write(VocabularyJSON())
		return err
	}
	if o.VocabularyCheck != "" {
		return runVocabularyCheck(o, out)
	}

	repo := o.Repo
	if repo == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}
		repo, err = FindRepoRoot(cwd)
		if err != nil {
			return err
		}
	}

	if o.Verify != nil {
		return runVerify(o, repo, out, errOut)
	}

	vocabulary, err := LoadRepoVocabulary(repo)
	if err != nil {
		return err
	}
	for _, notice := range vocabulary.Notices {
		fmt.Fprintln(errOut, notice)
	}

	layout := DefaultLayout(repo)
	layout.Vocabulary = &vocabulary
	if o.IncludeProposals {
		layout.ExtraRequirementsDirs = append(layout.ExtraRequirementsDirs, ProposalsDir())
	}

	model, err := Load(layout)
	if err != nil {
		return err
	}

	problems := Validate(model)
	for _, problem := range problems {
		fmt.Fprintln(errOut, problem)
	}

	if o.Check {
		staleErr := CheckFresh(layout, model)
		if staleErr != nil {
			fmt.Fprintln(errOut, staleErr)
		}
		if len(problems) > 0 || staleErr != nil {
			return fmt.Errorf("traceability check failed: %d problem(s)%s",
				len(problems), staleSuffix(staleErr))
		}
		if !o.Quiet {
			fmt.Fprintf(out, "traceability ok: %s\n", Summary(model))
		}
		return nil
	}

	if err := Write(layout, model); err != nil {
		return err
	}
	if !o.Quiet {
		fmt.Fprintf(out, "wrote %s (%s)\n", layout.GeneratedPath(), Summary(model))
	}

	// Writing still reports problems: regenerating a matrix with a gap in it is
	// not success, it just means the page now shows the gap.
	if len(problems) > 0 {
		return fmt.Errorf("%d traceability problem(s)", len(problems))
	}
	return nil
}

func staleSuffix(staleErr error) string {
	if staleErr == nil {
		return ""
	}
	return ", plus stale generated output"
}

func runVocabularyCheck(o RunOptions, out io.Writer) error {
	report, err := CheckVocabulary(o.VocabularyCheck)
	if err != nil {
		return err
	}
	if o.JSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return err
		}
	} else {
		RenderVocabularyReport(out, report)
	}
	if n := report.Conflicts(); n > 0 {
		return fmt.Errorf("vocabulary check failed: %d conflicting needs_* entr%s", n, plural(n, "y", "ies"))
	}
	return nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
