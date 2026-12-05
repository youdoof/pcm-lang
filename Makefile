.PHONY: verify check-fmt vet build test release-smoke

# Single entry point: every gate, in order, exits non-zero on first failure.
verify: check-fmt vet build test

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

# Build a host-native binary and run the full 35-case CLI acceptance suite
# against it (tools/acceptance/). Same cases the clean Windows and Ubuntu
# guests ran for the standalone release.
release-smoke:
	@tmp=$$(mktemp -d); \
	go build -o "$$tmp/pcm-lint" ./cmd/pcm-lint && \
	python3 tools/acceptance/run_acceptance.py --exe "$$tmp/pcm-lint"; \
	status=$$?; rm -rf "$$tmp"; exit $$status
