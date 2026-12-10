.PHONY: verify check-docs check-fmt vet build test cover release-smoke

# Single entry point: every gate, in order, exits non-zero on first failure.
verify: check-fmt check-docs vet build test cover

check-docs:
	@go run ./cmd/docscheck docs/lint.md

check-fmt:
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then \
		echo "gofmt needed on:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet:
	go vet ./...

build:
	go build ./...

test:
	go test -count=1 ./...

# Statement-coverage floor for the in-package internal/lint table tests.
# The CLI fixture suite in cmd/pcm-lint stays the contract layer; this gate
# catches drift in the unit suite (floor 98.9%, suite currently at 98.9% —
# raise the floor as coverage grows, never lower it to make a change pass).
cover:
	@go test -count=1 -coverprofile=cover.out ./internal/lint || { rm -f cover.out; exit 1; }
	@total=$$(go tool cover -func=cover.out | awk '/^total:/ {sub(/%/,"",$$3); print $$3}'); \
	rm -f cover.out; \
	echo "internal/lint statement coverage: $${total}%"; \
	if awk -v t="$$total" 'BEGIN { exit !(t + 0 < 98.9) }'; then \
		echo "FAIL: internal/lint coverage below the 98.9% floor."; \
		exit 1; \
	fi

# Build a host-native binary and run the full 101-case CLI acceptance suite
# against it (tools/acceptance/). Same cases the clean Windows and Ubuntu
# guests ran for the standalone release.
release-smoke:
	@tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	python3 tools/acceptance/run_acceptance.py --exe "$$tmp/pcm-lint"; \
	status=$$?; rm -rf "$$tmp"; exit $$status
