.PHONY: verify check-docs check-fmt check-scripts vet build test cover corpus corpus-real release-smoke premerge tag-ready

# Single entry point: every gate, in order, exits non-zero on first failure.
verify: check-fmt check-docs check-scripts vet build test cover corpus release-smoke

# Shape-check the guide, then run each of its example pairs against a fresh
# build and fail on any output that differs from the guide's, exactly.
check-docs:
	@tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	go run ./cmd/docscheck --exe "$$tmp/pcm-lint" docs/lint.md; \
	status=$$?; rm -rf "$$tmp"; exit $$status

check-fmt:
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then \
		echo "gofmt needed on:"; \
		echo "$$files"; \
		exit 1; \
	fi

# Offline checks for the release scripts: each tag-ready precondition
# refusal, in throwaway repos with local bare remotes and a stubbed gh.
check-scripts:
	@bash tools/release/tag-ready-test.sh

vet:
	go vet ./...

build:
	go build ./...

test:
	go test -count=1 ./...

# Statement-coverage floor for the in-package internal/lint table tests.
# The CLI fixture suite in cmd/pcm-lint stays the contract layer; this gate
# catches drift in the unit suite (floor 99.6%, suite currently at 99.6% —
# raise the floor as coverage grows, never lower it to make a change pass).
cover:
	@go test -count=1 -coverprofile=cover.out ./internal/lint || { rm -f cover.out; exit 1; }
	@total=$$(go tool cover -func=cover.out | awk '/^total:/ {sub(/%/,"",$$3); print $$3}'); \
	rm -f cover.out; \
	echo "internal/lint statement coverage: $${total}%"; \
	if awk -v t="$$total" 'BEGIN { exit !(t + 0 < 99.6) }'; then \
		echo "FAIL: internal/lint coverage below the 99.6% floor."; \
		exit 1; \
	fi

# Run the built binary over the committed lint-only fragments (tools/corpus/)
# and fail on any unexpected or missing finding. Each fragment pins its own
# findings; see tools/corpus/README.md for the format.
corpus:
	@tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	go run ./cmd/corpuscheck --exe "$$tmp/pcm-lint" tools/corpus; \
	status=$$?; rm -rf "$$tmp"; exit $$status

# Local-only drift report over the machine-local real-world corpus
# (.scratch/corpus/, Git-ignored). Compares every .para file with its manifest
# entry and reports unexpected findings, missing expectations, changed exit
# status, and unmanifested scripts. Deliberately NOT part of `make verify`:
# real scripts are evidence, never fixtures, so this never gates CI.
corpus-real:
	@if [ ! -f .scratch/corpus/manifest.json ]; then \
		echo "corpus-real: no local corpus manifest; nothing to report (see .scratch/corpus/README.md)"; \
		exit 0; \
	fi; \
	tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	go run ./cmd/corpusreal --exe "$$tmp/pcm-lint" --manifest .scratch/corpus/manifest.json; \
	status=$$?; rm -rf "$$tmp"; exit $$status

# Build a host-native binary and run the full 114-case CLI acceptance suite
# against it (tools/acceptance/). Same cases the clean Windows and Ubuntu
# guests ran for the standalone release. Chained into `make verify` so a
# manifest mismatch fails locally, not first in CI.
release-smoke:
	@tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	go run ./cmd/acceptcheck --exe "$$tmp/pcm-lint"; \
	status=$$?; rm -rf "$$tmp"; exit $$status

# Push the current feature branch to the private CI mirror (remote `mirror`)
# and wait for its full CI run, Windows included. Run before merging to master.
# Not part of `make verify`: it needs the network and the mirror remote.
premerge:
	@tools/premerge/premerge.sh

# On a clean master that matches origin/master: fast-forward the mirror's
# master, dispatch ci.yml there on master and wait for it, Windows included.
# Prints the run id and the tag command; never tags. Needs the network and
# the mirror remote, so it is not part of `make verify`.
tag-ready:
	@tools/release/tag-ready.sh
