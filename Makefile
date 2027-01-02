.PHONY: verify ratchet check-docs check-fmt check-scripts vet build test cover corpus corpus-real release-smoke generate check-lint fix-lint check-vscode check-pygments check-site build-site serve-site vsix notepadpp-zip pygments-wheel offline-copy premerge tag-ready

# Single entry point: every gate, in order, exits non-zero on first failure.
# It needs Go only; the VS Code extension, the Pygments lexer and the docs site
# have checks of their own: check-vscode, check-pygments and check-site. So do the
# linters: check-lint.
verify: check-fmt ratchet check-docs check-scripts vet build test cover corpus release-smoke

# with-tools: shell text that builds pcm-lint and pcm-fmt into a fresh temp
# directory, runs $(1) with $$pcm_lint and $$pcm_fmt set to their paths,
# removes the directory, and exits with $(1)'s status. Use as
# $(call with-tools,COMMAND), the parts of a longer COMMAND joined with &&.
with-tools = tmp=$$(mktemp -d); pcm_lint="$$tmp/pcm-lint"; pcm_fmt="$$tmp/pcm-fmt"; \
	go build -o "$$pcm_lint" ./cmd/pcm-lint && go build -o "$$pcm_fmt" ./cmd/pcm-fmt && $(1); \
	status=$$?; rm -rf "$$tmp"; exit $$status

# Shape-check the linter guide, then run each example of both guides against a
# fresh build and fail on any output that differs from the guide's, exactly.
# Then check the published examples: each script in examples/ and docs/reference/
# is formatted and draws no finding but those its markers name (the markers are
# described in cmd/docscheck/published.go). Last, check the labels and evidence
# links of every page of the docs site.
check-docs:
	@$(call with-tools,go run ./cmd/docscheck --exe "$$pcm_lint" docs/lint.md && \
		go run ./cmd/docscheck --fmt "$$pcm_fmt" docs/fmt.md && \
		go run ./cmd/docscheck --exe "$$pcm_lint" --fmt "$$pcm_fmt" examples docs/reference site/content)
	@go run ./cmd/docscheck --pages .

# node_modules and .venv are not ours: packages may ship Go files.
check-fmt:
	@files="$$(find . \( -name node_modules -o -name .venv \) -prune -o -name '*.go' -exec gofmt -l {} +)" || exit 1; \
	if [ -n "$$files" ]; then \
		echo "gofmt needed on:"; \
		echo "$$files"; \
		exit 1; \
	fi

# Offline checks for the release scripts: the platforms each CI or release run
# covers, the runner check and the release build flags; then each tag-ready refusal and a
# green run, in throwaway repos with local bare remotes and a stubbed gh. Then a
# check that an installed node_modules or .venv cannot fail `make verify`.
check-scripts:
	@bash tools/release/platforms-test.sh
	@bash tools/release/tag-ready-test.sh
	@bash tools/installed-packages-test.sh

vet:
	go vet ./...

build:
	go build ./...

test:
	go test -count=1 ./...

# Statement-coverage floors for the unit tests, one package a line in
# tools/ratchet/coverage-floors.txt. The CLI fixture suites in cmd/ stay the
# contract layer; this gate catches drift in the unit suites. Raise a floor as
# coverage grows; `make ratchet` fails when one is lowered.
floors = tools/ratchet/coverage-floors.txt
cover:
	@out=$$(go test -count=1 -cover $$(awk '!/^#/ && NF {print "./" $$1}' $(floors))) || { echo "$$out"; exit 1; }; \
	echo "$$out" | awk ' \
		NR == FNR { if ($$0 !~ /^#/ && NF) floor["pcm-lang/" $$1] = $$2; next } \
		match($$0, /coverage: [0-9.]+%/) { got[$$2] = substr($$0, RSTART + 10, RLENGTH - 11) } \
		END { for (p in floor) { \
			if (!(p in got) || got[p] + 0 < floor[p] + 0) { bad = 1; printf "FAIL: %s has %s%% statement coverage, below its floor of %s%%. Add tests.\n", p, got[p], floor[p] } \
			else printf "%s statement coverage: %s%% (floor %s%%)\n", p, got[p], floor[p] } \
			exit bad }' $(floors) -

# Fail when a gate is looser than on origin/master: a lower floor, a gate gone
# from verify or CI, a strict option off, a new suppression or skipped test. The
# comment at the top of cmd/ratchetcheck/main.go says how to loosen one on purpose.
ratchet:
	@go run ./cmd/ratchetcheck

# Run the built binary over the committed lint-only fragments (tools/corpus/)
# and fail on any unexpected or missing finding. Each fragment pins its own
# findings; see tools/corpus/README.md for the format. Then run pcm-fmt over its
# before-and-after pairs and the same fragments; see tools/fmt-corpus/README.md.
corpus:
	@$(call with-tools,go run ./cmd/corpuscheck --exe "$$pcm_lint" tools/corpus && \
		go run ./cmd/fmtcheck --fmt "$$pcm_fmt" --lint "$$pcm_lint" --pairs tools/fmt-corpus tools/corpus)

# Local-only drift report over the machine-local real-world corpus
# (.scratch/corpus/, Git-ignored). Compares every .para file with its manifest
# entry and reports unexpected findings, missing expectations, changed exit
# status, and unmanifested scripts. Checks pcm-fmt on the same scripts first;
# a failure there does not hide the drift report. Deliberately NOT part of `make verify`:
# real scripts are evidence, never fixtures, so this never gates CI.
corpus-real:
	@if [ ! -f .scratch/corpus/manifest.json ]; then \
		echo "corpus-real: no local corpus manifest; nothing to report (see .scratch/corpus/README.md)"; \
		exit 0; \
	fi; \
	$(call with-tools,{ go run ./cmd/fmtcheck --fmt "$$pcm_fmt" --lint "$$pcm_lint" .scratch/corpus || true; } && \
		go run ./cmd/corpusreal --exe "$$pcm_lint" --manifest .scratch/corpus/manifest.json)

# Build host-native binaries and run each tool's full CLI acceptance suite
# against its own (tools/acceptance/, tools/acceptance-fmt/). The pcm-lint
# suite holds the same cases the clean Windows and Ubuntu
# guests ran for the standalone release. Chained into `make verify` so a
# manifest mismatch fails locally, not first in CI.
release-smoke:
	@$(call with-tools,go run ./cmd/acceptcheck --exe "$$pcm_lint" && \
		go run ./cmd/acceptcheck --exe "$$pcm_fmt" --manifest tools/acceptance-fmt/manifest.json)

# Write every generated file again, from the function files and the pages in
# docs/reference/, the names of the files in docs/evidence/functions/, the
# headings of docs/lint.md and the colours in tools/highlight/palette.json.
# `make test` fails when a committed one is stale.
generate:
	go run ./cmd/catalogen

# Check the VS Code extension: install exactly what its lockfile lists,
# type-check it, and run its tests in plain Node, the shared highlighting
# samples included. Some tests build pcm-lint and run it. Needs Node and the
# network, so it is not part of `make verify`. Run it after a change to
# editors/vscode/ or something it reads.
check-vscode:
	cd editors/vscode && npm ci --ignore-scripts --no-audit --no-fund && npm test

# Check the Pygments lexer: install the package and the pinned versions of what it
# needs into a virtual environment, run its tests, the shared highlighting
# samples included, and check its types with mypy. Needs the network and Python 3.9 or later with venv, so it is
# not part of `make verify`. Run it after a change to lexers/pygments/ or
# something it reads. Choose another Python with
# make check-pygments PYTHON=python3.9; each version keeps its own environment in
# lexers/pygments/.venv/, which Git ignores.
PYTHON ?= python3
check-pygments:
	@venv="lexers/pygments/.venv/$$($(PYTHON) -c 'import sys; print("%d.%d" % sys.version_info[:2])')" && \
	python="$$venv/bin/python" && \
	export PYTHONDONTWRITEBYTECODE=1 PIP_DISABLE_PIP_VERSION_CHECK=1 && \
	$(PYTHON) -m venv "$$venv" && "$$python" --version && \
	"$$python" -m pip install --quiet --require-hashes --only-binary :all: \
		-r lexers/pygments/requirements-check.txt && \
	"$$python" -m pip install --quiet --force-reinstall --no-build-isolation --no-deps ./lexers/pygments && \
	"$$python" -m pip check && \
	"$$python" -m unittest discover -s lexers/pygments/tests && \
	if "$$python" -c 'import sys; sys.exit(sys.version_info < (3, 10))'; then \
		"$$python" -m pip install --quiet --require-hashes --only-binary :all: \
			-r lexers/pygments/requirements-types.txt && \
		types="$$PWD/$$python" && cd lexers/pygments && "$$types" -m mypy; \
	else echo "types not checked: mypy needs Python 3.10 or later"; fi

# Lint Go, shell, Python, TypeScript, JavaScript and CSS, and check the format of
# all but Go and shell. tools/lint/tool.sh downloads each pinned linter once. Needs
# the network and Linux amd64, so it is not part of `make verify`. Run it after a
# change to code in any of these languages; `make fix-lint` writes the safe fixes.
check-lint:
	@tools/lint/check.sh
fix-lint:
	@tools/lint/check.sh --fix

# Check the types of the docs site's JavaScript, then build it into
# site/public/ and test the result: Hugo, then the
# colours of PCM code. site/hugo.sh downloads the pinned Hugo once, and the npm
# packages come from the lockfile in site/. This publishes nothing. Needs Node
# 22.15 or later, the network and Linux amd64, so it is not part of
# `make verify`. Run it after a change to site/ or something it reads.
site-packages = cd site && npm ci --ignore-scripts --no-audit --no-fund
check-site:
	$(site-packages) && npm test

# Only build the docs site, into site/public/. The workflow deploy-site.yml runs
# this on every push to master and puts the result online.
build-site:
	$(site-packages) && npm run build

# Build the docs site and serve it on this machine, at
# http://127.0.0.1:8080/pcm-lang/, until Ctrl+C. PORT=9000 picks another port.
serve-site:
	$(site-packages) && npm run serve

# Package the VS Code extension with the pcm-lint and the pcm-fmt of every
# release platform as dist/pcm-lang-X.Y.Z.vsix, then check what the package
# holds. Give a release tag: make vsix TAG=vX.Y.Z. Without one, the version is
# the placeholder 0.0.0. Needs Node and the network. Run it on Linux: Windows
# cannot mark the Linux programs executable.
TAG ?= v0.0.0
vsix:
	@tools/release/vsix.sh "$(TAG)"

# Build the zip for Notepad++ users as dist/pcm-lang-notepadpp-X.Y.Z.zip: the
# language and completion files, the samples, the install notes and the licence.
# Give a release tag: make notepadpp-zip TAG=vX.Y.Z. Without one, the version is
# the placeholder 0.0.0. Needs Go only.
notepadpp-zip:
	@go run ./cmd/notepadpack --tag "$(TAG)" --out dist

# Build the wheel of the Pygments lexer as
# dist/pygments_pcm-X.Y.Z-py3-none-any.whl, check what it holds, then install it
# into a new virtual environment and run the package's tests there. Give a
# release tag: make pygments-wheel TAG=vX.Y.Z. Without one, the version is the
# placeholder 0.0.0. Needs Go, the network and the Python of check-pygments;
# PYTHON=python3.9 picks another one.
pygments-wheel:
	@tools/release/pygments-wheel.sh "$(TAG)" "$(PYTHON)"

# Build the docs site as a zip that a reader extracts and opens with no network
# and no server, as dist/pcm-lang-docs-offline-X.Y.Z.zip, and test the extracted
# copy in a real browser. Give a release tag: make offline-copy TAG=vX.Y.Z.
# Without one, the version is the placeholder 0.0.0. Needs what check-site needs,
# Python 3, and Google Chrome or Chromium; CHROME=/path/to/chrome picks one.
offline-copy:
	@tools/release/offline-copy.sh "$(TAG)"

# Push the current feature branch to the private CI mirror (remote `mirror`)
# and wait for its CI run on Linux and Windows amd64. Run before merging to master.
# Not part of `make verify`: it needs the network and the mirror remote.
premerge:
	@tools/premerge/premerge.sh

# On a clean master that matches origin/master: fast-forward the mirror's
# master, dispatch ci.yml there on master and wait for it to pass on all four
# platforms: Windows and Linux, each amd64 and arm64. Prints the run id and the
# tag command; never tags. Needs the network and the mirror remote, so it is not
# part of `make verify`.
tag-ready:
	@tools/release/tag-ready.sh
