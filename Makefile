.PHONY: all
all: build

ifneq (on,$(GO111MODULE))
export GO111MODULE := on
endif

#.PHONY: dep
dep:
	go mod download && go mod verify

.PHONY: build
build:
	git config core.hooksPath hooks
	go build .
#
# Tests-related tasks
#
.PHONY: unit-test
unit-test:
	@bash -c 'eval "$$(cd ../.. && tools/get-project-ci-params.sh gopowerscale)"; GITHUB_OUTPUT=/dev/null ../../.github/actions/go-code-tester/entrypoint.sh "$$CODE_COVERAGE_TARGET" "." "$$SKIP_LIST" "true" "$$SKIP_TEST" "$$RUN_TEST" "$$EXCLUDE_DIRECTORIES"'

.PHONY: coverage
coverage: build
	go test -json -covermode=atomic -coverpkg=./... -coverprofile goisilon_coverprofile.out ./... -run ^Test
