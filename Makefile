# Makefile for the foundry course repository.
# Recipes must be indented with tabs, not spaces.

GO ?= go

# Module number -> package directory (see the module list in COURSE.md).
M1 := ds/singly
M2 := ds/doubly
M3 := ds/circular
M4 := ds/stack
M5 := ds/queue
M6 := ds/deque
M7 := algo/monotonic
M8 := ds/hashmap
M9 := ds/cache
M10 := ds/binarytree
M11 := ds/bst
M12 := ds/avl
M13 := ds/rbtree
M14 := ds/heap
M15 := ds/trie
M16 := ds/segtree
M17 := ds/fenwick
M18 := ds/dsu
M19 := ds/graph
M20 := algo/topo
M21 := algo/shortest
M22 := algo/mst
M23 := algo/graphx
M24 := algo/sorting
M25 := algo/search
M26 := algo/window
M27 := algo/backtrack
M28 := algo/greedy
M29 := algo/dp
M30 := algo/strs
M31 := algo/bits
M32 := ds/skiplist
M33 := ds/probabilistic
M34 := ds/concurrent

CAPSTONES := $(notdir $(wildcard capstone/*/cmd/*))

.DEFAULT_GOAL := help
.PHONY: site-dev site-build help test test-m test-capstone race bench vet fmt build-capstones run clean skills skills-check

help: ## List the targets
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-18s %s\n", $$1, $$2}'
	@echo ""
	@echo "Variables: N=<module number>  P=<capstone name>  C=<capstone name>  ARGS=<arguments>"
	@echo "Capstones: $(CAPSTONES)"

test: ## Run all tests
	$(GO) test ./...

test-m: ## Test one module and its LeetCode solutions: make test-m N=12
	@test -n "$(N)" || { echo "usage: make test-m N=<module number 1-34>"; exit 2; }
	@test -n "$(M$(N))" || { echo "unknown module N=$(N); use a number from 1 to 34"; exit 2; }
	$(GO) test ./$(M$(N))/... ./problems/m$(shell printf '%02d' $(N))/...

test-capstone: ## Test one capstone: make test-capstone P=kvstore
	@test -n "$(P)" || { echo "usage: make test-capstone P=<name>  (one of: $(CAPSTONES))"; exit 2; }
	@test -d capstone/$(P) || { echo "unknown capstone P=$(P); one of: $(CAPSTONES)"; exit 2; }
	$(GO) test ./capstone/$(P)/...

race: ## Run all tests with the race detector
	$(GO) test -race ./...

bench: ## Run benchmarks only
	$(GO) test -run='^$$' -bench=. -benchmem ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## List files that gofmt would change (fails if any)
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

build-capstones: ## Build every capstone binary into bin/
	@mkdir -p bin
	@for c in $(CAPSTONES); do \
		echo "build bin/$$c"; \
		$(GO) build -o bin/$$c ./capstone/$$c/cmd/$$c || exit 1; \
	done

run: ## Run a capstone: make run C=kvstore ARGS="serve --addr :6380"
	@test -n "$(C)" || { echo "usage: make run C=<name> ARGS=\"<arguments>\"  (one of: $(CAPSTONES))"; exit 2; }
	@test -d capstone/$(C)/cmd/$(C) || { echo "unknown capstone C=$(C); one of: $(CAPSTONES)"; exit 2; }
	$(GO) run ./capstone/$(C)/cmd/$(C) $(ARGS)

skills: ## Copy .agents/skills to the Claude Code and Cursor skill folders
	@scripts/sync-skills.sh

skills-check: ## Fail if a skill copy differs from .agents/skills
	@scripts/sync-skills.sh --check

clean: ## Remove built binaries
	rm -rf bin

site-dev: ## Run the course website locally (needs Node 22+)
	cd site && npm install && npm run dev

site-build: ## Build the course website into site/dist
	cd site && npm ci && npm run build
