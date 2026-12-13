package reqtrace

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// VocabularyClass is how a repository's needs_* entry relates to the shared
// vocabulary (HMD_CLI_BARTLEBY_NERD007_SPEC004, _SPEC008).
type VocabularyClass string

const (
	// ClassCopy matches a shared entry. It is accepted, and can be removed.
	ClassCopy VocabularyClass = "copy"
	// ClassExtension adds to the vocabulary. It is the repository's to keep.
	ClassExtension VocabularyClass = "extension"
	// ClassConflict redefines a shared entry. It fails the build.
	ClassConflict VocabularyClass = "conflict"
)

// The manifest settings that carry vocabulary. Every other needs_* setting
// (needs_id_regex, needs_warnings, layouts and the like) is the repository's
// own and is not classified.
const (
	settingTypes        = "needs_types"
	settingExtraLinks   = "needs_extra_links"
	settingStatuses     = "needs_statuses"
	settingStatusStages = "needs_status_stages"
	settingFields       = "needs_fields"
	settingExtraOptions = "needs_extra_options"
	settingIDRequired   = "needs_id_required"
)

// VocabularyEntry is one needs_* entry in one manifest root.
type VocabularyEntry struct {
	Root    string          `json:"root"`
	Setting string          `json:"setting"`
	Key     string          `json:"key"`
	Class   VocabularyClass `json:"class"`
	Detail  string          `json:"detail,omitempty"`

	// For needs_status_stages: the status the alias resolves to, and whether
	// it got there through the deprecated "closed".
	target       string
	legacyClosed bool
}

// RepoVocabularyReport is the vocabulary check of one repository.
type RepoVocabularyReport struct {
	Repo     string            `json:"repo"`
	Manifest string            `json:"manifest"`
	Entries  []VocabularyEntry `json:"entries"`
	// UnknownStatuses are statuses used in the repository's documents that
	// are neither vocabulary statuses nor aliases, the repository's own
	// aliases included.
	UnknownStatuses []string `json:"unknown_statuses"`
}

// VocabularyReport is the vocabulary check of a workspace.
type VocabularyReport struct {
	Repos []RepoVocabularyReport `json:"repos"`
}

// Conflicts counts the conflicting entries.
func (r VocabularyReport) Conflicts() int {
	n := 0
	for _, repo := range r.Repos {
		for _, e := range repo.Entries {
			if e.Class == ClassConflict {
				n++
			}
		}
	}
	return n
}

// CheckVocabulary classifies every vocabulary entry in the manifests of a
// workspace: the directory itself when it is a repository, otherwise each of
// its immediate subdirectories that is one (holds meta-data/manifest.json).
func CheckVocabulary(workspace string) (VocabularyReport, error) {
	var report VocabularyReport

	var repos []string
	if isRepo(workspace) {
		repos = []string{workspace}
	} else {
		entries, err := os.ReadDir(workspace)
		if err != nil {
			return report, fmt.Errorf("reading workspace %s: %w", workspace, err)
		}
		for _, e := range entries {
			dir := filepath.Join(workspace, e.Name())
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && isRepo(dir) {
				repos = append(repos, dir)
			}
		}
	}
	if len(repos) == 0 {
		return report, fmt.Errorf("%s is not a repository and holds none (no meta-data/manifest.json)", workspace)
	}

	shared := Vocabulary()
	for _, dir := range repos {
		repo, err := checkRepoVocabulary(shared, dir)
		if err != nil {
			return report, err
		}
		report.Repos = append(report.Repos, repo)
	}
	return report, nil
}

func isRepo(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "meta-data", "manifest.json"))
	return err == nil && !info.IsDir()
}

func checkRepoVocabulary(shared NeedsVocabulary, dir string) (RepoVocabularyReport, error) {
	path := filepath.Join(dir, "meta-data", "manifest.json")
	report := RepoVocabularyReport{Repo: filepath.Base(dir), Manifest: path}

	m, err := readNeedsManifest(path)
	if err != nil {
		return report, err
	}
	if m.Name != "" {
		report.Repo = m.Name
	}

	for _, root := range m.Roots {
		entries, err := classifyRoot(shared, path, root)
		if err != nil {
			return report, err
		}
		report.Entries = append(report.Entries, entries...)
	}

	rv, err := repoVocabularyFrom(shared, path, m, false)
	if err != nil {
		return report, err
	}
	docs := filepath.Join(dir, "docs")
	if _, err := os.Stat(docs); err == nil {
		needs, err := ParseNeeds(docs, dir, Scheme{}, rv)
		if err != nil {
			return report, err
		}
		seen := map[string]bool{}
		for _, n := range needs {
			if n.Status != "" && n.Stage == StageUnknown && !seen[n.Status] {
				seen[n.Status] = true
				report.UnknownStatuses = append(report.UnknownStatuses, n.Status)
			}
		}
		sort.Strings(report.UnknownStatuses)
	}
	return report, nil
}

// classifyRoot classifies the vocabulary settings of one manifest root.
func classifyRoot(shared NeedsVocabulary, path string, root needsRoot) ([]VocabularyEntry, error) {
	var out []VocabularyEntry
	add := func(setting, key string, class VocabularyClass, detail string) {
		out = append(out, VocabularyEntry{Root: root.Name, Setting: setting, Key: key, Class: class, Detail: detail})
	}
	bad := func(setting string, err error) error {
		return fmt.Errorf("%s: bartleby root %q: %s: %w", path, root.Name, setting, err)
	}

	types, err := root.needTypes(path)
	if err != nil {
		return nil, err
	}
	for _, t := range types {
		s, ok := shared.typeByDirective(t.Directive)
		switch {
		case !ok:
			add(settingTypes, t.Directive, ClassExtension, "")
		case s.Title == t.Title && s.Prefix == t.Prefix:
			add(settingTypes, t.Directive, ClassCopy, "")
		default:
			add(settingTypes, t.Directive, ClassConflict, fmt.Sprintf(
				"title %q, prefix %q; the shared vocabulary has title %q, prefix %q", t.Title, t.Prefix, s.Title, s.Prefix))
		}
	}

	if raw, ok := root.Config[settingExtraLinks]; ok {
		var links []LinkType
		if err := json.Unmarshal(raw, &links); err != nil {
			return nil, bad(settingExtraLinks, err)
		}
		for _, l := range links {
			s, found := LinkType{}, false
			for _, candidate := range shared.LinkTypes {
				if candidate.Option == l.Option {
					s, found = candidate, true
				}
			}
			switch {
			case !found:
				add(settingExtraLinks, l.Option, ClassExtension, "")
			case s.Outgoing == l.Outgoing && s.Incoming == l.Incoming:
				add(settingExtraLinks, l.Option, ClassCopy, "")
			default:
				add(settingExtraLinks, l.Option, ClassConflict, fmt.Sprintf(
					"labels %q / %q; the shared vocabulary has %q / %q", l.Outgoing, l.Incoming, s.Outgoing, s.Incoming))
			}
		}
	}

	if raw, ok := root.Config[settingStatuses]; ok {
		names, err := statusNames(raw)
		if err != nil {
			return nil, bad(settingStatuses, err)
		}
		listed := map[string]bool{}
		for _, name := range names {
			listed[name] = true
			if shared.isStatus(name) {
				add(settingStatuses, name, ClassCopy, "")
			} else {
				add(settingStatuses, name, ClassConflict,
					"not a shared status; needs_statuses cannot be extended")
			}
		}
		var missing []string
		for _, s := range shared.Statuses {
			if !listed[s.Name] {
				missing = append(missing, s.Name)
			}
		}
		if len(missing) > 0 {
			add(settingStatuses, "(list)", ClassConflict,
				"omits the shared statuses "+strings.Join(missing, ", ")+"; needs_statuses can only repeat the shared list")
		}
	}

	for _, status := range sortedKeys(root.StatusStages) {
		e := classifyStatusStage(shared, status, root.StatusStages[status])
		e.Root = root.Name
		out = append(out, e)
	}

	if raw, ok := root.Config[settingFields]; ok {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			return nil, bad(settingFields, err)
		}
		for _, name := range sortedKeys(fields) {
			class, detail := classifyField(shared, name, fields[name])
			add(settingFields, name, class, detail)
		}
	}

	if raw, ok := root.Config[settingExtraOptions]; ok {
		names, err := optionNames(raw)
		if err != nil {
			return nil, bad(settingExtraOptions, err)
		}
		for _, name := range names {
			if contains(shared.RequiredOptions, name) {
				add(settingExtraOptions, name, ClassConflict, "a core option every need carries; it cannot be redefined")
			} else {
				add(settingExtraOptions, name, ClassExtension, "")
			}
		}
	}

	if raw, ok := root.Config[settingIDRequired]; ok {
		var required bool
		if err := json.Unmarshal(raw, &required); err != nil {
			return nil, bad(settingIDRequired, err)
		}
		if required == contains(shared.RequiredOptions, "id") {
			add(settingIDRequired, fmt.Sprint(required), ClassCopy, "")
		} else {
			add(settingIDRequired, fmt.Sprint(required), ClassConflict, "the shared vocabulary requires an id on every need")
		}
	}

	return out, nil
}

// classifyStatusStage classifies one needs_status_stages entry: an alias the
// repository adds (extension), a shared alias or status repeated unchanged
// (copy), or one mapped elsewhere or to something that is not a status
// (conflict). A target of "closed" is read as superseded.
func classifyStatusStage(shared NeedsVocabulary, status, target string) VocabularyEntry {
	key := normaliseStatus(status)
	to := normaliseStatus(target)
	e := VocabularyEntry{Setting: settingStatusStages, Key: key}
	if to == legacyClosedStage {
		to, e.legacyClosed = "superseded", true
	}
	e.target = to

	if !shared.isStatus(to) {
		e.Class = ClassConflict
		e.Detail = fmt.Sprintf("maps status %q to %q, which is not a status in the shared vocabulary", key, target)
		return e
	}
	sharedTarget, isAlias := shared.StatusAliases[key]
	switch {
	case shared.isStatus(key) && key == to:
		e.Class = ClassCopy
	case shared.isStatus(key):
		e.Class = ClassConflict
		e.Detail = fmt.Sprintf("maps status %q to %q, but %q is a shared status", key, target, key)
	case isAlias && sharedTarget == to:
		e.Class = ClassCopy
	case isAlias:
		e.Class = ClassConflict
		e.Detail = fmt.Sprintf("maps status %q to %q, but the shared vocabulary maps it to %q", key, target, sharedTarget)
	default:
		e.Class = ClassExtension
	}
	return e
}

// classifyField classifies one needs_fields entry. The vocabulary holds the
// status field, whose allowed values are the shared statuses, and the other
// required options, which are core and cannot be redefined.
func classifyField(shared NeedsVocabulary, name string, raw json.RawMessage) (VocabularyClass, string) {
	if !contains(shared.RequiredOptions, name) {
		return ClassExtension, ""
	}
	if name != "status" {
		return ClassConflict, "a core option every need carries; it cannot be redefined"
	}
	var field struct {
		Schema struct {
			Enum []string `json:"enum"`
		} `json:"schema"`
	}
	if err := json.Unmarshal(raw, &field); err != nil {
		return ClassConflict, fmt.Sprintf("not a field definition: %v", err)
	}
	var want []string
	for _, s := range shared.Statuses {
		want = append(want, s.Name)
	}
	got := append([]string(nil), field.Schema.Enum...)
	sort.Strings(got)
	sort.Strings(want)
	if reflect.DeepEqual(got, want) {
		return ClassCopy, ""
	}
	return ClassConflict, fmt.Sprintf("allows statuses %v; the shared vocabulary has %v", field.Schema.Enum, want)
}

// statusNames reads a needs_statuses list: objects with a name, or strings.
func statusNames(raw json.RawMessage) ([]string, error) {
	return namesFrom(raw, "name")
}

// optionNames reads a needs_extra_options list: strings, or objects with a name.
func optionNames(raw json.RawMessage) ([]string, error) {
	return namesFrom(raw, "name")
}

func namesFrom(raw json.RawMessage, field string) ([]string, error) {
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	var names []string
	for _, item := range items {
		var name string
		if err := json.Unmarshal(item, &name); err == nil {
			names = append(names, name)
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal(item, &obj); err != nil {
			return nil, fmt.Errorf("entry %s is neither a string nor an object", item)
		}
		name, ok := obj[field].(string)
		if !ok || name == "" {
			return nil, fmt.Errorf("entry %s has no %q", item, field)
		}
		names = append(names, name)
	}
	return names, nil
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// needsManifest is what the vocabulary needs from a manifest: its name and
// each bartleby root's config.
type needsManifest struct {
	Name  string
	Roots []needsRoot // sorted by name
}

type needsRoot struct {
	Name         string
	Config       map[string]json.RawMessage
	StatusStages map[string]string
}

func readNeedsManifest(path string) (needsManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return needsManifest{}, err
	}
	var raw struct {
		Name     string `json:"name"`
		Bartleby struct {
			Roots map[string]struct {
				Config map[string]json.RawMessage `json:"config"`
			} `json:"roots"`
		} `json:"bartleby"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return needsManifest{}, fmt.Errorf("parsing %s: %w", path, err)
	}

	m := needsManifest{Name: strings.TrimSpace(raw.Name)}
	for _, name := range sortedKeys(raw.Bartleby.Roots) {
		root := needsRoot{Name: name, Config: raw.Bartleby.Roots[name].Config}
		if stages, ok := root.Config[settingStatusStages]; ok {
			if err := json.Unmarshal(stages, &root.StatusStages); err != nil {
				return m, fmt.Errorf("%s: bartleby root %q: %s must map statuses to statuses: %w",
					path, name, settingStatusStages, err)
			}
		}
		m.Roots = append(m.Roots, root)
	}
	return m, nil
}

// needTypes reads the root's needs_types. Only the vocabulary fields are
// read; colour and style are presentation.
func (r needsRoot) needTypes(path string) ([]NeedType, error) {
	raw, ok := r.Config[settingTypes]
	if !ok {
		return nil, nil
	}
	var types []NeedType
	if err := json.Unmarshal(raw, &types); err != nil {
		return nil, fmt.Errorf("%s: bartleby root %q: %s: %w", path, r.Name, settingTypes, err)
	}
	for i, t := range types {
		if strings.TrimSpace(t.Directive) == "" {
			return nil, fmt.Errorf("%s: bartleby root %q: %s entry %d has no directive", path, r.Name, settingTypes, i)
		}
	}
	return types, nil
}

// repoVocabularyFrom extends the shared vocabulary with a manifest's types and
// status aliases. strict makes a conflicting alias an error; otherwise the
// conflicting alias is left out, which is what the vocabulary check wants: it
// reports the conflict and goes on to find the statuses in use.
func repoVocabularyFrom(shared NeedsVocabulary, path string, m needsManifest, strict bool) (RepoVocabulary, error) {
	rv := RepoVocabulary{Shared: shared, aliases: map[string]string{}}
	seen := map[string]bool{}
	for _, t := range shared.Types {
		seen[t.Directive] = true
		rv.Directives = append(rv.Directives, t.Directive)
	}
	for alias, status := range shared.StatusAliases {
		rv.aliases[alias] = status
	}

	closedUsed := false
	for _, root := range m.Roots {
		types, err := root.needTypes(path)
		if err != nil {
			return rv, err
		}
		for _, t := range types {
			if !seen[t.Directive] {
				seen[t.Directive] = true
				rv.Directives = append(rv.Directives, t.Directive)
			}
		}
		for _, status := range sortedKeys(root.StatusStages) {
			e := classifyStatusStage(shared, status, root.StatusStages[status])
			if e.Class == ClassConflict {
				if strict {
					return rv, fmt.Errorf("%s: bartleby root %q: %s %s", path, root.Name, settingStatusStages, e.Detail)
				}
				continue
			}
			closedUsed = closedUsed || e.legacyClosed
			rv.aliases[e.Key] = e.target
		}
	}
	if closedUsed {
		rv.Notices = append(rv.Notices, fmt.Sprintf(
			"%s: %s maps to %q, which is deprecated and read as %q; map to %q instead",
			path, settingStatusStages, legacyClosedStage, "superseded", "superseded"))
	}
	return rv, nil
}

// RenderVocabularyReport writes the report, one line per entry and per
// unknown status.
func RenderVocabularyReport(w io.Writer, r VocabularyReport) {
	for _, repo := range r.Repos {
		for _, e := range repo.Entries {
			line := fmt.Sprintf("%s: root %s: %s %s: %s", repo.Repo, e.Root, e.Setting, e.Key, e.Class)
			if e.Detail != "" {
				line += " (" + e.Detail + ")"
			}
			fmt.Fprintln(w, line)
		}
		for _, s := range repo.UnknownStatuses {
			fmt.Fprintf(w, "%s: status %q is in use but is neither a status nor an alias\n", repo.Repo, s)
		}
	}
	copies, extensions := 0, 0
	for _, repo := range r.Repos {
		for _, e := range repo.Entries {
			switch e.Class {
			case ClassCopy:
				copies++
			case ClassExtension:
				extensions++
			}
		}
	}
	fmt.Fprintf(w, "%d repositories: %d copy, %d extension, %d conflict\n",
		len(r.Repos), copies, extensions, r.Conflicts())
}
