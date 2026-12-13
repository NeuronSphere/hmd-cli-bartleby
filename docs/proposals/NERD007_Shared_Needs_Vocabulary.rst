.. NERD007 Shared needs vocabulary: one owner for need types, statuses and link types

NERD007 Shared Needs Vocabulary
===============================

.. req:: Bartleby shall own the needs vocabulary (need types, the status ladder, link types and required options), ship it as the default shared Sphinx configuration, and let repositories only extend it
    :id: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062, nep058

    Goal: one definition of the sphinx-needs vocabulary that every
    NeuronSphere repository renders with, owned by Bartleby. The rendered
    ``needs.json`` and ``reqtrace`` read that same definition, and they are
    the only readers of needs. A repository may add to the vocabulary and may
    never redefine it.

    In scope:

    - the vocabulary as one data file, owned by the ``reqtrace`` module in
      this repository and exported from it;
    - the default Sphinx configuration in the ``hmd-tf-bartleby`` image
      declaring the vocabulary: ``needs_types``, ``needs_statuses``,
      ``needs_extra_links`` and the options every need carries;
    - extend-only merging of a repository's manifest ``bartleby`` config, and
      a build failure on a conflicting redefinition;
    - ``reqtrace`` taking its directive set and its status-to-stage table
      from the same vocabulary, so ``approved`` is a stage of its own;
    - a migration that is additive and reversible for the manifests that
      copy ``needs_*`` settings today.

    Out of scope:

    - storing status anywhere but the documents. Bartleby renders needs; it
      records nothing. The document (or the tracker the document names) owns
      a need's status, and no status is written to a graph;
    - editing other repositories' manifests. Each repository migrates in its
      own commit (``HMD_CLI_BARTLEBY_NERD007_SPEC008``);
    - any consumer of ``needs.json`` or of ``reqtrace``'s listing. Consumers
      read what these produce and keep no vocabulary of their own;
    - the ``:verify:`` option, which is withdrawn: a requirement is verified
      by a linked passing test that names the specification's id;
    - the listing's ladder position, branch heads and the index cache
      (the parts of NERD006 not folded in here; see "Relation to NERD006");
    - presentation (colours, styles, layouts) and ``needs_id_regex``, which
      stay per repository.

    Acceptance: a repository with no ``needs_*`` settings in its manifest
    renders ``.. question::`` and ``.. decision::`` needs, a ``:satisfies:``
    link and an ``approved`` status with no sphinx-needs warning;
    ``reqtrace`` reports that ``approved`` need at stage ``approved``; a
    repository that adds a need type renders it beside the shared ones; a
    repository that redefines a shared type, status or link type fails its
    build with an error naming the setting; and every manifest that copies
    the vocabulary today builds unchanged.

Created 2026-12-13, from NEP062 ("Run Records for Teams of Agents", section
"The needs vocabulary") and NEP058 ("Work Model: Systems, Needs and Teams of
Agents", section "Needs") in ``hmd-core-arch-docs``.

Motivation
----------

- **The vocabulary is copied, not owned.** The shared ``conf.py`` in
  ``hmd-tf-bartleby`` declares no need types, statuses or link types. Sixteen
  repositories' manifests set ``needs_*`` values in their ``bartleby`` roots,
  often once per root. Six of them copy one list of six types; another
  declares nine, and others a list of their own. ``conf.py`` applies a manifest's config by replacing each global,
  so a repository's ``needs_types`` replaces the whole list rather than adding
  to it.
- **Status is free text.** No repository declares ``needs_statuses``, so
  Sphinx accepts any ``:status:``. ``reqtrace`` keeps its own table of
  statuses to stages, and that table has no ``approved``: an approved need
  reads as ``unknown``.
- **Link kinds appear in no document.** The work model's need-to-need link
  kinds (``hmd-lang-work``, ``need_links_need.kind``: ``satisfies``,
  ``refines``, ``verifies``, ``serves``) have no sphinx-needs link type, so
  ``:links:`` is the only link a document can write and the kind is lost.

Relation to NERD006
-------------------

Two drafts numbered NERD006 exist on unmerged branches. The status ladder in
both is folded in here, and this NERD supersedes those parts once approved:

- ``HMD_CLI_BARTLEBY_NERD006_SPEC001`` on ``docs/nep058-needs-ladder`` ("one
  ordered ladder"): the ladder and its table of raw statuses move into the
  vocabulary (``HMD_CLI_BARTLEBY_NERD007_SPEC001``) and ``reqtrace`` reads
  them from there (``HMD_CLI_BARTLEBY_NERD007_SPEC006``);
- ``HMD_CLI_BARTLEBY_NERD006_SPEC001`` on ``feat/reqtrace-status-stages``
  ("approved and accepted map to a new approved stage"): the same.

NERD006's other specifications (the ladder position in the listing, needs on
branch heads, the cache by commit, an exported stage lookup) are not changed
by this NERD. Where they need the ladder, they read it from the vocabulary.

Specifications
--------------

.. spec:: The vocabulary is one data file owned by the reqtrace module
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC001
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    ``src/go/reqtrace/vocabulary.json`` is the only definition of the needs
    vocabulary. It is embedded in the module, returned by an exported
    ``Vocabulary()`` call, and printed by ``reqtrace -vocabulary`` as JSON.
    It holds:

    - ``version``: an integer raised on every change;
    - ``types``: ``req`` (Requirement, ``R_``), ``spec`` (Specification,
      ``S_``), ``impl`` (Implementation, ``I_``), ``test`` (Test Case,
      ``T_``), ``question`` (Open Question, ``Q_``) and ``decision``
      (Decision, ``D_``), the directive, title and prefix every copy in use
      today already agrees on; and ``feature`` (Feature, ``F_``),
      ``initiative`` (Initiative, ``INIT_``), ``project`` (Project,
      ``PROJ_``), as the repositories that declare them already do, and
      ``bug`` (Bug, ``B_``), which no repository declares yet. Other types,
      such as ``nep``, stay repository extensions;
    - ``statuses``: the ladder ``draft``, ``proposed``, ``approved``,
      ``in_progress``, ``implemented``, in that order, and the closing
      statuses ``deferred`` and ``superseded``;
    - ``status_aliases``: each legacy status ``reqtrace`` recognises today
      mapped to one ladder or closing status (for example ``accepted`` to
      ``approved``, ``done`` to ``implemented``, ``withdrawn`` and
      ``rejected`` to ``superseded``);
    - ``link_types``: per ``HMD_CLI_BARTLEBY_NERD007_SPEC002``, empty until
      that specification is implemented;
    - ``required_options``: ``id`` and ``status``.

    No other file in this repository, and no code, lists any of these
    values.

    Verified by: Go test ``TestVocabularyContent`` in ``src/go/reqtrace``
    (``go test ./...``).

.. spec:: The link types are the work model's link kinds, derived and not copied
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC002
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    The vocabulary's ``link_types`` are exactly the values of
    ``need_links_need.kind`` in ``hmd-lang-work``, at the version this module
    pins: today ``satisfies``, ``refines``, ``verifies`` and ``serves``. Each
    is a sphinx-needs link type whose outgoing and incoming labels are the
    kind and its passive form (``satisfies`` / ``satisfied by``). The generic
    ``:links:`` option stays, as an untyped link.

    The language pack owns the kinds. The module reads them from the Go
    package ``hmd-lang-work`` publishes (NEP062, rollout step 3) and does not
    keep its own list; raising the pinned version is how a new kind arrives.

    This specification is implemented once ``hmd-lang-work``'s Go module is
    published where this repository's CI can resolve it. The other
    specifications do not wait for it: until then ``link_types`` is empty and
    ``:links:`` remains the only link.

    Verified by: Go test ``TestLinkTypesMatchWorkModel`` in
    ``src/go/reqtrace`` (``go test ./...``), which compares the vocabulary
    with the pinned package's enum.

.. spec:: The default Sphinx configuration declares the vocabulary
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC003
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    The ``hmd-tf-bartleby`` image writes ``needs_vocabulary.json`` beside its
    ``conf.py`` at image build, from ``reqtrace -vocabulary`` of the
    ``reqtrace`` release the image pins. The file is generated and never
    edited by hand. ``conf.py`` sets from it, before any repository config is
    applied:

    - ``needs_types``, ``needs_statuses`` and ``needs_extra_links``;
    - ``needs_id_required = True``, and a ``needs_warnings`` entry that
      names every need with no ``:status:``.

    When the file is missing or unreadable, the build stops with an error
    naming the path. It does not fall back to an empty vocabulary.

    Each build writes the file it used beside ``needs.json`` in the
    builder's output directory.

    Verified by: Robot test ``Shared Needs Vocabulary Renders Without
    Repository Config`` in ``test/bartleby_cli.robot`` (tagged with this
    id), on a fixture repository whose manifest has no ``needs_*`` setting.

.. spec:: A repository may extend the vocabulary; a conflicting redefinition fails the build
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC004
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    A root's ``config`` in the manifest no longer replaces ``needs_types``,
    ``needs_extra_links``, ``needs_fields`` or ``needs_extra_options``. Each
    entry is merged with the shared ones by its key (directive, link type
    name or option name):

    - a key the vocabulary does not hold is added;
    - a key the vocabulary holds, with the same title and prefix (types) or
      the same labels (link types), is accepted, and the build prints one
      notice per root naming the entries that can be removed;
    - a key the vocabulary holds, with a different title, prefix or label,
      stops the build with an error that names the manifest root, the key,
      the repository's value and the shared value.

    Presentation fields (colour, style) are not part of the vocabulary and
    stay the repository's.

    ``needs_statuses`` cannot be extended: a root that sets it to anything
    but the shared list stops the build with the same kind of error. No
    setting overrides the vocabulary silently.

    Verified by: Robot tests ``Repository Need Type Extends Shared
    Vocabulary``, ``Identical Copy Of Shared Need Type Builds With Notice``
    and ``Conflicting Need Type Redefinition Fails The Build`` in
    ``test/bartleby_cli.robot`` (tagged with this id).

.. spec:: A status outside the ladder warns, naming the need, and does not fail the build
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC005
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    A need whose ``:status:`` is not one of the vocabulary's statuses gets
    the sphinx-needs status warning, which names the need's id and its
    status. The build still succeeds, so a repository with legacy status
    text keeps rendering while it migrates. A status alias
    (``HMD_CLI_BARTLEBY_NERD007_SPEC001``) is not a declared status and
    warns the same way.

    Verified by: Robot test ``Status Outside The Ladder Warns And Builds``
    in ``test/bartleby_cli.robot`` (tagged with this id).

.. spec:: reqtrace reads the same vocabulary, so approved is a stage of its own
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC006
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    ``reqtrace`` takes from ``Vocabulary()``:

    - the directives it parses: the vocabulary's types plus the
      repository's added types. A repository's ``needs_types`` adds to them
      and never replaces them;
    - its stages: the statuses, in ladder order, with ``unknown`` for a
      status neither the statuses nor the aliases hold. ``approved`` and
      ``accepted`` are stage ``approved``; ``superseded``, ``withdrawn`` and
      ``rejected`` are stage ``superseded``. The raw status is kept beside
      the stage.

    Its built-in status table is removed. A repository's
    ``needs_status_stages`` may add an alias to an existing status; one
    that maps a shared status or a shared alias elsewhere is an error
    naming the manifest and the status, under the rule of
    ``HMD_CLI_BARTLEBY_NERD007_SPEC004``. ``needs_status_stages`` that maps
    to ``closed`` is read as ``superseded``, with a deprecation notice on
    standard error once per repository.

    Verified by: Go tests ``TestApprovedIsAStage`` and
    ``TestRepoStatusAliasConflictFails`` in ``src/go/reqtrace``
    (``go test ./...``).

.. spec:: reqtrace refuses a needs.json rendered with another vocabulary version
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC007
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    When ``reqtrace`` reads a ``needs.json`` (``-verify``), it reads the
    ``needs_vocabulary.json`` written beside it
    (``HMD_CLI_BARTLEBY_NERD007_SPEC003``). If that file is missing, or its
    ``version`` differs from ``Vocabulary()``'s, ``reqtrace`` exits non-zero
    with an error naming both versions and which side to update. The
    renderer and the checker never judge needs with different vocabularies.

    Verified by: Go test ``TestVerifyRejectsVocabularyMismatch`` in
    ``src/go/reqtrace`` (``go test ./...``).

.. spec:: Repositories migrate one at a time, additively and reversibly, tracked by a vocabulary check
    :id: HMD_CLI_BARTLEBY_NERD007_SPEC008
    :links: HMD_CLI_BARTLEBY_NERD007
    :status: approved
    :tags: nep062

    The shared vocabulary takes effect with the image and ``reqtrace``
    releases that implement this NERD. No other repository's manifest is
    edited as part of it. A copy that matches the vocabulary keeps building
    (``HMD_CLI_BARTLEBY_NERD007_SPEC004``), so the release changes no
    existing build's result.

    ``reqtrace -vocabulary-check`` over a workspace reports, per repository
    and manifest root, each ``needs_*`` entry as one of ``copy`` (matches a
    shared entry; removable), ``extension`` (adds to the vocabulary) or
    ``conflict`` (redefines a shared entry), and the statuses in use that
    are neither statuses nor aliases. It exits non-zero only on a
    ``conflict``.

    Each repository removes its ``copy`` entries in its own commit, and
    keeps its extensions. Reverting that commit restores a building
    manifest, because an identical copy is accepted.

    Verified by: Go test ``TestVocabularyCheckClassifiesEntries`` in
    ``src/go/reqtrace`` (``go test ./...``), over a test workspace of three
    repositories holding a copy, an extension and a conflict.

Decisions
---------

Taken when the requirement was refined (2026-12-13):

1. **No ``tests`` link type.** ``verifies`` covers a test naming the
   specification it checks. NEP062's list of link types is amended to match
   ``hmd-lang-work``.
2. **Shared types.** ``feature``, ``bug``, ``initiative`` and ``project``
   are shared (``HMD_CLI_BARTLEBY_NERD007_SPEC001``). ``nep`` stays a
   repository extension.
3. **A vocabulary version mismatch fails** (``HMD_CLI_BARTLEBY_NERD007_SPEC007``).
4. **The other specifications ship before the link types.**
   ``HMD_CLI_BARTLEBY_NERD007_SPEC002`` waits for ``hmd-lang-work``'s Go
   module to be published where CI can resolve it.
