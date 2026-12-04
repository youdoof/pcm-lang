.PHONY: verify check-fmt vet build test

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
