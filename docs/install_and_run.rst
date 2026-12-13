.. bartleby installation and development

Bartleby Install and Run
==========================

Installation
-------------

Install via Homebrew — macOS (recommended)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

.. code-block:: bash

    brew install neuronsphere/tap/bartleby

That is the whole thing: the ``neuronsphere/tap`` prefix registers the tap and
installs the cask in one step. The prefix is **required** — bartleby is not in
Homebrew core, so a bare ``brew install bartleby`` will not find it.

You get a self-contained Go binary; no Python runtime. Docker (or Colima) must
be running when you execute builds.

To upgrade:

.. code-block:: bash

    brew update
    brew upgrade --cask bartleby

Install on Linux
~~~~~~~~~~~~~~~~~

Homebrew supports casks on macOS only, so on Linux take the binary straight
from the `release page
<https://github.com/neuronsphere/hmd-cli-bartleby/releases/latest>`_:

.. code-block:: bash

    VERSION=2.0.0
    ARCH="$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')"
    curl -fsSL "https://github.com/neuronsphere/hmd-cli-bartleby/releases/download/v${VERSION}/bartleby_${VERSION}_linux_${ARCH}.tar.gz" \
      | tar -xz -C /tmp bartleby
    sudo install -m 755 /tmp/bartleby /usr/local/bin/bartleby

Releases carry ``linux/amd64`` and ``linux/arm64`` builds alongside the macOS
ones.

Build from Source
~~~~~~~~~~~~~~~~~~

Clone the repository and build with Make:

.. code-block:: bash

    git clone https://github.com/neuronsphere/hmd-cli-bartleby.git
    cd hmd-cli-bartleby
    make build

The binary is written to ``src/go/bartleby/build/bartleby``.

Legacy Installation (Python CLI)
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

.. note::

   The Python CLI has been superseded by the Go binary above, which now covers
   everything it did — including ``bartleby.sources``, ``--gather``,
   ``configure``, ``$HMD_HOME`` environment loading, and per-builder config.
   Unlike the Python version it talks to the Docker API directly: no
   ``docker-compose`` binary, and no ``docker-compose-<shell>.yaml`` written into
   ``target/``. Compose was only ever needed to pass pip credentials as a secret,
   and a bind-mounted file does that job.

   These instructions are retained for anyone still on the ``hmd bartleby``
   plugin.

The HMD CLI Bartleby tool can be installed using ``pip`` and specifying the HMD pypi server (via command line or using
a pip config file).

.. code-block:: bash

    pip install hmd-cli-bartleby


Running the Bartleby Transform
--------------------------------

``bartleby`` builds the repository it is run from, so run it from the repository
root. It reads ``meta-data/manifest.json`` and ``meta-data/VERSION`` there, mounts
the repository into the transform container, and writes output to
``target/bartleby/``.

.. code-block:: bash

    bartleby                  # every builder configured for every root document
    bartleby html             # HTML only
    bartleby pdf              # PDF only
    bartleby docx             # Word document
    bartleby pptx             # PowerPoint deck
    bartleby slides           # RevealJS slideshow
    bartleby puml             # render docs/**/*.puml to images
    bartleby update-image     # re-pull the transform image
    bartleby configure        # write defaults to $HMD_HOME/.config/hmd.env
    bartleby reqs             # generate the requirements traceability matrix
    bartleby skills           # list the bundled agent skills
    bartleby agents           # list the bundled agents
    bartleby version          # print the version

Selecting builders and root documents
~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~

``--shell`` selects builders and ``--root-doc`` selects root documents. Both take
a comma-separated list, or ``all``:

.. code-block:: bash

    bartleby --shell html,pdf
    bartleby --root-doc guide,api
    bartleby html --root-doc guide

Anything named in a root's ``builders`` array is a valid ``--shell`` value. A
builder no root declares is an error that lists what is available, rather than a
silent success. The subcommands are shorthand for a single builder, so combining
one with a contradictory ``--shell`` is also an error.

Options
~~~~~~~

.. list-table::
   :header-rows: 1
   :widths: 30 70

   * - Flag
     - Effect
   * - ``-s, --shell``
     - Builder(s) to run. Comma-separated, or ``all`` (default).
   * - ``-r, --root-doc``
     - Root document(s) to build, by manifest key. Comma-separated, or ``all``.
   * - ``-a, --autodoc``
     - Generate Python API docs with autosummary. Requires ``src/python/``; the
       CLI warns and continues without it when there is no Python package.
   * - ``-g, --gather``
     - Gather sibling repositories' docs before building. Only valid from an
       ``hmd-docs-bartleby`` checkout that sits next to ``hmd-lib-bartleby-demos``.
   * - ``--title``
     - Document title. Defaults to ``<repo>-<version>``. Sanitized for LaTeX.
   * - ``--no-timestamp-title``
     - Omit the timestamp the container appends to output document names.
   * - ``--confidential``
     - Stamp documents with ``HMD_BARTLEBY_CONFIDENTIALITY_STATEMENT``.
   * - ``--default-logo``
     - Logo URL for HTML and PDF unless one of the two below overrides it.
   * - ``--html-default-logo``
     - HTML logo URL.
   * - ``--pdf-default-logo``
     - PDF cover image URL.
   * - ``--image``
     - Transform image to run, e.g. ``hmd-tf-bartleby:local``. Used as given, in
       preference to the registry and version variables.
   * - ``--version``
     - Print the version and exit.

Titles are sanitized automatically: spaces, underscores, and the other characters
that break LaTeX text mode or a Makefile target are replaced with hyphens, and the
CLI prints a note when it changes what you passed.

Environment
~~~~~~~~~~~

If ``HMD_HOME`` is set, ``bartleby`` loads ``$HMD_HOME/.config/hmd.env`` before it
does anything else, so shared defaults do not have to be exported by hand. Values
already present in the environment win over the file. A missing ``HMD_HOME`` or a
missing file is not an error; a file that exists but cannot be read or parsed
produces a warning and the build continues.

``bartleby configure`` writes to that same file.

.. list-table::
   :header-rows: 1
   :widths: 40 60

   * - Variable
     - Effect
   * - ``BARTLEBY_IMAGE``
     - Transform image to run, used exactly as given. Overrides the two variables
       below; the ``--image`` flag overrides it in turn.
   * - ``HMD_CONTAINER_REGISTRY``
     - Registry holding the transform image. Defaults to ``ghcr.io/neuronsphere``.
   * - ``HMD_TF_BARTLEBY_VERSION``
     - Transform image tag. Defaults to ``stable``.
   * - ``HMD_BARTLEBY_DEFAULT_LOGO``
     - Default logo URL. Also ``_HTML_`` and ``_PDF_`` variants.
   * - ``HMD_BARTLEBY_CONFIDENTIAL``
     - Turn on the confidentiality stamp without the flag. Accepts ``true``,
       ``1``, ``yes``, ``on``, in any case.
   * - ``HMD_BARTLEBY_CONFIDENTIALITY_STATEMENT``
     - The text that stamp uses.
   * - ``HMD_BARTLEBY_<SHELL>_CONFIG``
     - Per-builder Sphinx config as a JSON object, e.g.
       ``HMD_BARTLEBY_PDF_CONFIG='{"papersize": "a4paper"}'``. The manifest's
       ``bartleby.config.builders.<shell>`` takes precedence over it.
   * - ``HMD_BARTLEBY__<SHELL>__<KEY>``
     - A single per-builder config value. Highest precedence of the config layers.
   * - ``HMD_HOME``
     - Root of the NeuronSphere config directory: supplies ``.config/hmd.env``
       and ``bartleby/styles/`` (see *Custom Style Overrides*).
   * - ``PIP_USERNAME`` / ``PIP_PASSWORD``
     - Credentials for autodoc installs from a private index. When both are set
       the CLI writes a temporary ``pip.conf`` (mode 600), mounts it as the
       container's pip secret, and deletes it afterwards. Otherwise ``~/.pip/pip.conf``
       is used if present.
   * - ``DOCKER_HOST`` and the other ``DOCKER_*`` variables
     - Honoured as usual. With no ``DOCKER_HOST`` the CLI asks the active docker
       context, then falls back to the Colima, Docker Desktop, and Rancher socket
       locations — so Colima works without exporting anything.

Interrupting a build
~~~~~~~~~~~~~~~~~~~~

Ctrl-C cancels the build and removes the container it started, so the next run
does not trip over a leftover container with the same name.

Agent Skills and Agents
-----------------------

Bartleby ships the agent skills that describe how to do documentation and
requirements work with it, along with the agents that do it, embedded in the
binary. Installing them needs no network access and no repository checkout:

.. code-block:: bash

    bartleby skills                       # list what is bundled
    bartleby skills install               # install all of them to ~/.claude/skills
    bartleby skills install add-requirement
    bartleby skills show check-traceability

.. list-table::
   :header-rows: 1
   :widths: 30 70

   * - Skill
     - Covers
   * - ``add-nerd``
     - Writing a NERD — a proposal for a change — with sphinx-needs directives.
   * - ``add-requirement``
     - Adding or amending a requirement in ``docs/requirements/``, and covering
       it with a test in the same change.
   * - ``check-traceability``
     - Diagnosing a failing traceability check: uncovered requirements, untagged
       tests, a stale matrix, and the judgment about what a tag may claim.
   * - ``combine-docs``
     - Stitching several repositories' documentation into one build.
   * - ``document-api``
     - Documenting a microservice API in RST.
   * - ``plan-docs``
     - Deciding what kind of document a piece of content is and where it
       belongs, using the Diátaxis four-mode model, and auditing a doc set
       against it.
   * - ``write-from-template``
     - Choosing a document template for that kind and filling it in — a rubric
       over The Good Docs Project templates.
   * - ``diagram-c4``
     - Architecture diagrams with the C4 model, in PlantUML, rendered by this
       pipeline. The C4 macros come from PlantUML's standard library, so they
       need no network at render time.
   * - ``review-prose``
     - Style review against the Google developer documentation style guide.
   * - ``review-plain-language``
     - The harder question a style guide does not ask: can the reader find what
       they need, understand it first time, and act on it. Also where the
       :rfc:`2119` keyword discipline belongs.
   * - ``review-vale``
     - Enforcing the mechanical half of a style review with Vale, so human
       review is spent on judgment.

Agents work the same way, under ``bartleby agents``:

.. code-block:: bash

    bartleby agents
    bartleby agents install

.. list-table::
   :header-rows: 1
   :widths: 30 70

   * - Agent
     - Covers
   * - ``rst-doc-expert``
     - Authoring, organising, and building RST documentation with bartleby.

The two differ only in the shape they install as. A skill becomes
``<dir>/<name>/SKILL.md``; an agent becomes ``<dir>/<name>.md``, which is what
an agent runtime reads out of its agents directory.

``--project`` installs into ``.claude/skills`` or ``.claude/agents`` in the
current directory instead of the home directory, so they travel with a checkout
rather than being installed once per machine:

.. code-block:: bash

    bartleby skills install --project
    bartleby agents install --project

Installing is safe to repeat. One already present and identical is reported as
current and left alone; one that **differs** is also left alone, since it may
carry local edits, and reported so you can look at it. ``--force`` overwrites.

The review skills stack rather than duplicate: ``review-vale`` catches what a
machine can, ``review-prose`` applies a style guide by judgment, and
``review-plain-language`` asks whether the document works at all. Run them in
that order.

The requirements skills work in any repository, not only this one. They drive
``reqtrace``, which is licensed Apache-2.0 and installs on its own — no Docker,
no Python, nothing outside the Go standard library:

.. code-block:: bash

    brew install neuronsphere/tap/reqtrace   # macOS
    go install github.com/neuronsphere/hmd-cli-bartleby/src/go/reqtrace/cmd/reqtrace@latest

Its own cask, deliberately: a project can adopt the requirements practice
without adopting Bartleby. ``reqtrace -check`` needs only a repository with
requirements in ``docs/requirements/``.

If you already have Bartleby, the same tool is built in — no second install:

.. code-block:: bash

    bartleby reqs             # regenerate docs/requirements/traceability.rst
    bartleby reqs --check     # fail on a gap or stale output; for CI

Both are front doors onto one function, so they cannot disagree about what a
check means. Neither needs Docker or Sphinx.

The shared needs vocabulary
~~~~~~~~~~~~~~~~~~~~~~~~~~~

The need types, the status ladder, the status aliases, the link types and the
options every need carries are defined once, in ``src/go/reqtrace/vocabulary.json``
(NERD007). ``reqtrace`` judges needs with it, and the ``hmd-tf-bartleby`` image
renders documentation with it, so a repository needs no ``needs_*`` settings of
its own to declare them:

.. code-block:: bash

    reqtrace -vocabulary                  # print the vocabulary as JSON
    reqtrace -vocabulary-check ..         # classify every repository's needs_* entries
    reqtrace -vocabulary-check . -json    # the same for one repository, as JSON
    bartleby reqs --vocabulary            # the same tool, from bartleby

``-vocabulary-check`` takes a repository, or a directory of repositories, and
reports each ``needs_*`` entry in each manifest root as ``copy`` (it repeats a
shared entry and can be removed), ``extension`` (it adds to the vocabulary and
stays) or ``conflict`` (it redefines a shared entry, which fails the
documentation build). It also lists the statuses in use that are neither
statuses nor aliases. It exits non-zero only on a conflict. A repository
removes its copies in a commit of its own; reverting that commit still builds,
because an identical copy is accepted.

Each need's raw ``:status:`` normalises to a *stage*: the status itself, the
status an alias names (``accepted`` is ``approved``; ``withdrawn`` and
``rejected`` are ``superseded``), or ``unknown``. A repository may add an alias
in its manifest's ``needs_status_stages``; mapping a shared status or a shared
alias elsewhere is an error naming the manifest and the status. A mapping to
``closed`` is read as ``superseded``, with a deprecation notice. A repository's
``needs_types`` add to the shared types; they never replace them.

``reqtrace -verify`` reads the ``needs_vocabulary.json`` a bartleby build writes
beside ``needs.json``, and refuses to judge needs rendered with another
vocabulary version, saying which side, the image or ``reqtrace``, to update.


Configuring Multiple Root Documents
-----------------------------------

Bartleby can render multiple different root documents with different builders available to each. For example, you might want to render one toctree 
for PDF outputs and another for HTML. The below config enables that. It should be put in the ``meta-data/manifest.json`` file of the project.

Alongside the manifest's other top-level keys:

.. code-block:: json

    {
        "bartleby": {
            "roots": {
                "html_doc": {
                    "root_doc": "index",
                    "builders": ["html"]
                },
                "pdf_doc": {
                    "root_doc": "pdf_index",
                    "builders": ["pdf"]
                }
            }
        }
    }

Each entry should contain a ``root_doc`` property equal to the name of the root RST file to use, without the ``.rst`` extension.
The paths are relative to the ``docs/`` directory.
The entry should also have an array of ``builders`` that can render this document. The values in the array should be valid options sent to the ``--shell`` flag, i.e. html, pdf, revealjs, confluence.

A builder may instead be given as an object, which lets it carry its own Sphinx
config:

.. code-block:: json

    {
        "bartleby": {
            "roots": {
                "html_doc": {
                    "root_doc": "index",
                    "builders": [
                        "html",
                        {"shell": "pdf", "config": {"papersize": "a4paper"}}
                    ]
                }
            }
        }
    }

Builder config is merged from four layers, lowest priority first: the root's own
``config``, then ``bartleby.config.builders.<shell>`` (or the
``HMD_BARTLEBY_<SHELL>_CONFIG`` JSON environment variable when the manifest has
none), then a builder object's inline ``config``, then any
``HMD_BARTLEBY__<SHELL>__<KEY>`` environment variables.

When a specific shell is specified on the command line, only documents with that value in their ``builders`` array will be rendered. For example, running ``bartleby --shell html`` or the shortcut ``bartleby html`` will only render the ``html_doc`` document.


Rendering RevealJS Slideshows
------------------------------

Bartleby supports rendering RST documents as RevealJS slideshows via the ``slides`` subcommand.
The ``hmd-tf-bartleby`` transform image includes the ``sphinx-revealjs`` extension, so no additional
installation is needed.

To use this feature, add ``"revealjs"`` to the ``builders`` array for the desired root document in
``meta-data/manifest.json``:

.. code-block:: json

    {
        "bartleby": {
            "roots": {
                "presentation": {
                    "root_doc": "slides_index",
                    "builders": ["revealjs"]
                }
            }
        }
    }

Then render the slideshow with:

.. code-block:: bash

    bartleby slides

You can also target a specific root document:

.. code-block:: bash

    bartleby slides --root-doc presentation

Alternatively, the ``--shell`` flag still works:

.. code-block:: bash

    bartleby --shell revealjs

Combining External Documentation Sources
-----------------------------------------

Bartleby can pull documentation from multiple external repositories into a single combined site. This uses
``pre_build_artifacts`` to download build artifacts from other repos and ``bartleby.sources`` to configure
how docs are staged and injected into the toctree.

**Step 1: Configure pre_build_artifacts**

In ``meta-data/manifest.json``, declare the build artifacts to download:

.. code-block:: json

    {
        "build": {
            "pre_build_artifacts": [
                ["hmd-ms-transform@1.0:build", "target/artifacts/transform"],
                ["hmd-ms-deployment@0.1:build", "target/artifacts/deployment"]
            ]
        }
    }

**Step 2: Configure bartleby.sources**

Add a ``bartleby.sources`` section to the manifest. Each key becomes a staging directory under ``docs/_sources/``:

.. code-block:: json

    {
        "bartleby": {
            "sources": {
                "transform": {
                    "artifact_path": "target/artifacts/transform",
                    "docs_root": "docs",
                    "title": "Transform Service API"
                },
                "deployment": {
                    "artifact_path": "target/artifacts/deployment",
                    "docs_root": "docs",
                    "title": "Deployment Service API"
                }
            },
            "roots": {
                "index": {
                    "root_doc": "index",
                    "builders": ["html", "pdf"]
                }
            }
        }
    }

Source configuration fields:

- **key** (e.g., ``"transform"``): Name used as the staging directory under ``docs/_sources/``
- **artifact_path** (optional): Where ``pre_build_artifacts`` downloaded the build artifact, relative to the repo root
- **docs_root** (optional, default ``"docs"``): Subdirectory within the artifact containing RST files
- **title**: Display name used as the toctree caption

If ``artifact_path`` is omitted, the key is treated as a path relative to ``docs/`` and docs must already be in place.

**Step 3: Control toctree placement (optional)**

Add the ``.. bartleby-sources::`` marker directive in your ``index.rst`` to control where the external
toctree entries are inserted:

.. code-block:: rst

    Welcome
    =======

    .. toctree::
       :maxdepth: 2
       :caption: Local Docs

       local/overview

    .. bartleby-sources::

    Indices and tables
    ==================

If no marker is present, Bartleby inserts entries before the "Indexes and tables" or "Indices and tables"
heading. If neither is found, entries are appended to the end of the file.

**Step 4: Build**

Run a full build (downloads artifacts then runs Bartleby):

.. code-block:: bash

    hmd build

Or run pre-build artifacts separately, then Bartleby:

.. code-block:: bash

    hmd build -pdo
    bartleby

Bartleby will automatically stage the external docs, inject toctree entries, run the Sphinx transform,
and clean up staging files and restore ``index.rst`` afterwards (even if the build fails).

Custom Style Overrides
-----------------------

Bartleby supports custom style overrides at two levels:

1. **Global** — organisation-wide defaults stored at ``$HMD_HOME/bartleby/styles/``
2. **Per-repo** — project-specific overrides in the repo's ``docs/`` directory

**Precedence:** Built-in defaults < global (``$HMD_HOME``) < per-repo (``docs/``). The repo always wins.

Global Style Directory
~~~~~~~~~~~~~~~~~~~~~~

Create subdirectories under ``$HMD_HOME/bartleby/styles/`` for each output format:

.. code-block:: text

    $HMD_HOME/bartleby/styles/
      revealjs/
        _static/
          corporate-theme.css
          logo.png
        _templates/
          revealjs/section.html
        conf_overrides.json
      html/
        _static/
          custom.css
        _templates/
          layout.html
        conf_overrides.json
      pdf/
        _static/
          cover-logo.png
        conf_overrides.json

Each format subdirectory can contain:

- ``_static/`` — Static assets (CSS, images, JS) copied into the Sphinx ``_static`` directory
- ``_templates/`` — Jinja2 templates that override Sphinx defaults
- ``conf_overrides.json`` — Sphinx configuration values applied at build time

Per-Repo Style Overrides
~~~~~~~~~~~~~~~~~~~~~~~~~

Place overrides directly in the repo's ``docs/`` directory:

- ``docs/_static/`` — Static assets (these already work with Bartleby)
- ``docs/_templates/`` — Jinja2 template overrides
- Sphinx config overrides via the ``config`` key in ``meta-data/manifest.json``

Because per-repo files are copied after global files, they take precedence. Any file with the
same name in both global and per-repo will use the per-repo version.

conf_overrides.json
~~~~~~~~~~~~~~~~~~~~

The ``conf_overrides.json`` file sets Sphinx configuration variables. Each key-value pair is
injected into ``conf.py`` at build time using ``globals()[key] = value``.

**RevealJS example:**

.. code-block:: json

    {
        "revealjs_theme": "night",
        "revealjs_css_files": ["_static/corporate-theme.css"]
    }

**HTML example:**

.. code-block:: json

    {
        "html_theme": "furo",
        "html_theme_options": {
            "sidebar_hide_name": true
        }
    }

**PDF example:**

.. code-block:: json

    {
        "latex_theme": "manual",
        "latex_elements": {
            "preamble": "\\usepackage{charter}"
        }
    }

Disabling Default Styles
~~~~~~~~~~~~~~~~~~~~~~~~~~

To completely replace the built-in ``styles.css``, set ``disable_default_styles`` to ``true``
in either ``conf_overrides.json`` or the manifest ``config``:

.. code-block:: json

    {
        "disable_default_styles": true
    }

Additional Setup
-----------------

Ensure the ``hmd-tf-bartleby`` image is built locally using the hmd docker build tool (``hmd docker build`` from the
repository root) prior to running the bartleby CLI. The bartleby CLI will look for a local image under the registry name in
the HMD_CONTAINER_REGISTRY environment variable (defaults to the HMD registry) in order to run the transform.

Developing Against a Local Transform Image
-------------------------------------------

The rendering itself happens inside ``hmd-tf-bartleby``, so changing Sphinx
configuration, the doctools, or the container entrypoint means building that image
and pointing this CLI at the result. From a checkout of that repository:

.. code-block:: bash

    cd hmd-tf-bartleby
    make image-local          # builds hmd-tf-bartleby:local from the working tree

Then run any build against it:

.. code-block:: bash

    cd ../some-docs-repo
    bartleby --image hmd-tf-bartleby:local html

    # or, for a whole shell session
    export BARTLEBY_IMAGE=hmd-tf-bartleby:local
    bartleby html

``--image`` is used exactly as given, which is the point: a locally built image has
no registry prefix and no release version, so ``HMD_CONTAINER_REGISTRY`` and
``HMD_TF_BARTLEBY_VERSION`` cannot name it. Those two variables remain the way to
select a *published* image — a specific released tag, or a different registry.

The local build needs no network and no private index credentials: it takes
``plantuml.jar`` from an image already on the machine and installs the transform's
Python package from source. A code-only change rebuilds in seconds because the pip
layer is cached.

Reading the logs of a failed build
-----------------------------------

Everything the container produces lands under ``target/bartleby/logs/``:

.. list-table::
   :header-rows: 1
   :widths: 40 60

   * - File
     - Contents
   * - ``<builder>.log``
     - Everything Sphinx and, for PDF, ``latexmk`` printed. Complete, and long.
   * - ``<builder>-warnings.log``
     - Only the warnings and errors Sphinx reported. Start here: a document that
       does not build usually explains itself in a line or two of this file.
   * - ``<builder>-latex-*.log``
     - LaTeX's own log for a PDF build — undefined control sequences, missing
       fonts, overfull boxes. Copied out of the ``latex/`` build tree.

A build that fails now exits non-zero and names those files. Older transform
images logged the Sphinx exit code and exited 0, so a broken document looked like
a clean build; if you see that behaviour, the image predates the fix — run
``bartleby update-image``.

Asking Claude What Went Wrong
------------------------------

A Sphinx or LaTeX failure is usually explained somewhere in the log, in terms that
assume you know Sphinx internals. ``bartleby explain`` makes one request to Claude
with the evidence that matters and asks for the answer:

.. code-block:: bash

    bartleby explain                    # explains the most recent build
    bartleby explain --builder pdf      # a particular builder's log
    bartleby explain --log path/to.log  # a specific file
    bartleby explain --dry-run          # print what would be sent, send nothing

Or have a failed build explain itself:

.. code-block:: bash

    bartleby html --explain
    export BARTLEBY_EXPLAIN=1           # for a whole session

The explanation is **advisory and never changes the outcome**: the build's own
error and exit code are what you get back, whether the explanation succeeds, fails,
or cannot run for want of credentials. The answer is also written to
``target/bartleby/logs/<builder>-explain.md``.

What gets sent
~~~~~~~~~~~~~~

One request, carrying: the Sphinx warnings in full, the tail of the build log, the
LaTeX error slice for a PDF build, the repository name, version and manifest, and
**the source lines every warning refers to**. That last part is what makes the
answers useful — a citation of ``index.rst:8`` means little without the lines
around it. Sphinx cites paths inside the container's temporary directory, so those
are mapped back to the repository's own files.

The payload is capped, and anything dropped to fit is listed inside the request so
the model knows the evidence is partial. **This sends excerpts of your
documentation to the Anthropic API.** Nothing is sent unless you ask; ``--dry-run``
prints the exact payload.

Credentials and cost
~~~~~~~~~~~~~~~~~~~~

Credentials come from the Anthropic SDK's usual sources — ``ANTHROPIC_API_KEY``,
``ANTHROPIC_AUTH_TOKEN``, a profile from ``ant auth login``, or workload identity
federation. With none of those, the command says so and sends nothing.

The default model is ``claude-opus-5``, which is roughly five cents for a typical
build log. ``--model`` or ``BARTLEBY_EXPLAIN_MODEL`` overrides it —
``claude-haiku-4-5`` costs about a cent and handles the common cases.

Replacing the prompt
~~~~~~~~~~~~~~~~~~~~

The built-in prompt asks for the cause, the file and line, and a concrete fix. To
use your own, in precedence order: ``--prompt-file``,
``BARTLEBY_EXPLAIN_PROMPT_FILE``, ``BARTLEBY_EXPLAIN_PROMPT`` for a short inline
instruction, or a ``.bartleby/explain-prompt.md`` committed in the documentation
repository — useful when a project has house conventions worth telling the model
about. The CLI reports which prompt it used.

Requirements and Traceability
------------------------------

What the CLI must do is written down as sphinx-needs requirements under
:doc:`requirements/index`, and every requirement is linked to the tests that
verify it. Coverage is declared in the test source — a ``// Requirements:`` doc
comment on a Go test, ``[Tags]`` on a Robot test — and the matrix is generated
from those declarations:

.. code-block:: bash

    make reqs          # regenerate docs/requirements/traceability.rst
    make reqs-check    # fail on a gap, a bad reference, or a stale matrix
    make check         # fmt + vet + unit tests + reqs-check

``make check`` needs neither Docker nor Sphinx, so the traceability rules hold on
a laptop and in CI. Adding a requirement without a test, or a test without a
requirement, fails the check.

Development Setup
-------------------

After building a new ``hmd-tf-bartleby`` image locally, you need to set the environment variable ``HMD_TF_BARTLEBY_VERSION`` to the new tag created.
By default, the tag will be the contents of ``./meta-data/VERSION`` and ``-linux-<amd64|arm64>`` based on the architecture you are running.
For example on Intel machines with VERSION as 0.1, the tag will be ``0.1-linux-amd64``. 
So, you can run and test your newly built local image by setting ``export HMD_TF_BARTLEBY_VERSION=0.1-linux-amd64``.