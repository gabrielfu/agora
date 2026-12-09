.PHONY: dry-release release test test-cov lint gc ci

dry-release:
	goreleaser release --snapshot --clean

release:
	git tag -a $(TAG) -m $(TITLE)
	git push origin $(TAG)
	goreleaser release

test:
	go test ./...

test-cov:
	go test ./... -coverprofile=coverage.out

lint:
	golangci-lint run ./...

gc:
	bash scripts/gc/run.sh

ci: lint test
