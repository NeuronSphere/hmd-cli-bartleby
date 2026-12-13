# reqtrace

Generates and checks a requirements traceability matrix from sphinx-needs directives and
test annotations.

Requirements are declared in `docs/requirements/*.rst` as `.. req::` / `.. spec::`
directives. Coverage is declared where the test lives — a Go test in a `// Requirements:`
doc comment, a Robot test in its `[Tags]`. `reqtrace` reads both sides and writes
`docs/requirements/traceability.rst`, failing when a requirement has no test, a test
references a requirement that does not exist, or the generated matrix is stale.

## Use

```sh
go install github.com/neuronsphere/hmd-cli-bartleby/src/go/reqtrace/cmd/reqtrace@latest

reqtrace                 # regenerate the matrix
reqtrace -check          # fail on a gap or stale output; for CI
reqtrace -repo /path     # explicit repository root (default: walk up for meta-data/manifest.json)
reqtrace -quiet          # print nothing on success
reqtrace -vocabulary     # print the shared needs vocabulary (vocabulary.json) as JSON
reqtrace -vocabulary-check DIR
                         # classify the needs_* manifest entries of a repository, or a
                         # directory of repositories, as copy, extension or conflict;
                         # exit non-zero on a conflict
```

## The needs vocabulary

`vocabulary.json` is the one definition of the sphinx-needs vocabulary: need types, the
status ladder and its closing statuses, status aliases, link types and the options every
need carries. It is embedded in this module and returned by `Vocabulary()`. The
`hmd-tf-bartleby` image renders documentation with the vocabulary of the `reqtrace`
release it pins, and writes it beside `needs.json` as `needs_vocabulary.json`;
`reqtrace -verify` refuses a `needs.json` rendered with another vocabulary version. Raise
`version` on every change to the file.

Or as a library:

```go
import "github.com/neuronsphere/hmd-cli-bartleby/src/go/reqtrace"
```

## Licence

**Apache License 2.0** — see `LICENSE`.

This module is licensed separately from the rest of the repository, which is under the
Business Source License 1.1. `reqtrace` is a self-contained tool with no dependencies
outside the Go standard library, carved out into its own module so it can be consumed by
projects that cannot take a BSL dependency.

## Layout

This is a nested Go module. Its version tags therefore carry the directory prefix:

```sh
git tag src/go/reqtrace/v0.1.0
```

Plain `v0.1.0` tags apply to the repository root module, not to this one.
