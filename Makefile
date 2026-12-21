# Every tape under vhs/ except the two that other tapes Source.
TAPES := $(filter-out vhs/settings.tape vhs/project.tape,$(wildcard vhs/*.tape))

.PHONY: build test gifs

build: ## Build ship at the repository root
	go build -o ship .

test: ## Run the test suite
	go test ./...

gifs: build ## Re-record the docs GIFs from vhs/*.tape (needs vhs: brew install vhs)
	@for tape in $(TAPES); do vhs $$tape || exit 1; done
