# Weft developer tasks. Standard Go targets use Docker via scripts/go.sh.
# build-native and test-native-browser use the installed host Go toolchain.
# Console tests use the Dockerfile's web toolchain.

GO        := ./scripts/go.sh
COMPOSE   := docker compose
VERSION   ?= dev
NAMESPACE ?= weft
GRAPH     ?= examples/graphs/software-factory.yaml
# Hosted OpenAI-compatible endpoint for test-llm-cloud and eval-cloud; the
# key is WEFT_CLOUD_API_KEY in the local .env (never committed, never echoed).
CLOUD_URL   ?= https://generativelanguage.googleapis.com/v1beta/openai/
CLOUD_MODEL ?= gemini-3.5-flash

.PHONY: egress-image test-egress test-environment-policy help build test test-compose test-go test-web test-sandbox test-sandbox-capacity test-environment-context lint fmt up down logs images k8s-render clean

help: ## Show targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-12s %s\n", $$1, $$2}'

build: ## Build weftd and weft binaries into server/bin
	$(GO) build -o bin/weftd ./cmd/weftd
	$(GO) -C ../agents/eino build -o ../../server/bin/weft-eino-agent ./cmd/weft-eino-agent
	$(GO) build -o bin/weft ./cmd/weft
	$(GO) build -o bin/weft-egress ./cmd/weft-egress
	GOOS=linux CGO_ENABLED=0 $(GO) build -o bin/weft-preview-linux ./cmd/weft-preview
	GOOS=linux CGO_ENABLED=0 $(GO) build -o bin/weft-workspace-journal-linux ./cmd/weft-workspace-journal

egress-image: ## Build the managed proxy image inside the dedicated sandbox daemon
	./scripts/build-egress-image.sh

test-egress: ## Real runtime/build/setup HTTP/HTTPS allowlist and isolation checks on the dedicated daemon
	./scripts/test-egress.sh

test-environment-policy: ## Installation policy network checks on the dedicated daemon (cached alpine:3.22 required)
	./scripts/test-environment-policy.sh

.PHONY: check review review-approve test-pre-push
# The Go integration suites start their own compilers and subprocesses.
check: export GOFLAGS ?= -p=1
check: lint test test-pre-push ## Run local lint, Go and web tests, and the pre-push hook regression

review review-approve: export BASE ?= refs/remotes/origin/main
review review-approve: export CANDIDATE ?= HEAD
review: ## Report checks and review requirements for BASE..CANDIDATE
	.githooks/review report "$$BASE" "$$CANDIDATE"

review-approve: ## Sign a sensitive review for BASE..CANDIDATE in a maintainer terminal
	.githooks/review approve "$$BASE" "$$CANDIDATE"

test: test-go test-web ## Run Go and web test suites

test-pre-push: ## Check hook ref filtering and verify the outgoing commit using a Git fixture
	python3 -B scripts/test_pre_push_pty.py
	sh scripts/test-pre-push.sh

test-go: ## Go unit + integration tests (memory/fs/sqlite; live brokers via WEFT_TEST_* env)
	$(GO) test ./...
	$(GO) -C ../agents/eino test ./...

# Bound Vitest workers in the shared container toolchain to leave CPU for jsdom.
test-web: ## Type-check and run the web console tests (Vitest, jsdom)
	image=$$(docker build -q --target web-source .) && \
		docker run --rm "$$image" sh -ec 'pnpm exec tsc --noEmit && pnpm test --maxWorkers=2'

test-compose: ## Reviewed Compose services on the dedicated daemon (cached alpine:3.22 required)
	./scripts/test-compose-runtime.sh

test-sandbox: ## Sandbox hardening and isolation checks (running Compose daemon and cached images required)
	./scripts/test-sandbox-runtime.sh

test-sandbox-capacity: ## Real sandbox capacity/cgroup checks (running dedicated daemon and local Go required)
	./scripts/test-sandbox-capacity.sh

test-environment-context: ## Real COPY/ADD sandbox checks (running dedicated daemon and local Go required)
	./scripts/test-environment-context.sh

lint: ## gofmt check and go vet
	@out=$$(docker run --rm -v "$$(pwd):/repo" -w /repo golang:1.26-alpine gofmt -l server agents/eino) || exit $$?; \
	  if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	$(GO) vet ./...
	$(GO) -C ../agents/eino vet ./...

fmt: ## Format Go code
	docker run --rm -v "$$(pwd):/repo" -w /repo golang:1.26-alpine gofmt -w server agents/eino

up: ## Start the full stack (platform + observability)
	$(COMPOSE) up -d --build

down: ## Stop the stack (volumes are kept; use `docker compose down -v` to wipe)
	$(COMPOSE) down

logs: ## Follow control-plane logs
	$(COMPOSE) logs -f weftd

images: ## Build all container images
	docker build --build-arg VERSION=$(VERSION) -t weft/weftd:$(VERSION) .
	docker build -t weft/agents:$(VERSION) agents/eino
	docker build -f Dockerfile.sandbox -t weft/sandbox:$(VERSION) .   # outside Compose; Compose builds it inside sandbox-daemon

.PHONY: test-python-free-images
test-python-free-images: ## Build and inspect Go/web build stages and shipped images in a clean checkout
	./scripts/test-python-free-images.sh

k8s-render: ## Render platform manifests (kustomize) and agent runtimes for GRAPH
	kubectl kustomize deploy/kubernetes
	@echo "---"
	$(GO) run ./cmd/weft k8s render -f ../$(GRAPH) --namespace $(NAMESPACE) || true

clean: ## Remove build outputs
	rm -rf server/bin web/dist

.PHONY: test-e2e test-e2e-smoke
test-e2e-smoke: ## Chromium smoke against a disposable backend (Go, Node, Git, Playwright Chromium required)
	cd server && go test -tags e2e ./cmd/weft-e2e
	cd web && pnpm run test:e2e:smoke

test-e2e: ## Chromium browser journey against a disposable backend (Go, Node, Git, Playwright Chromium required)
	cd server && go test -tags e2e ./cmd/weft-e2e
	cd web && pnpm run test:e2e

.PHONY: test-e2e-real
test-e2e-real: ## Browser journey with shell.exec on the running dedicated sandbox daemon
	cd server && go test -tags e2e ./cmd/weft-e2e
	cd web && pnpm run test:e2e:real

.PHONY: eval-local
eval-local: ## Measure the native coding runtime with local Ollama models (EVAL_MODELS=llama3.2:latest,... EVAL_GUIDANCE=small EVAL_WORKFLOW=factory EVAL_REPEAT=3)
	WEFT_EVAL_OLLAMA_URL=$${WEFT_EVAL_OLLAMA_URL:-http://host.docker.internal:11434} WEFT_EVAL_MODELS=$${EVAL_MODELS:-llama3.2:latest} WEFT_EVAL_GUIDANCE=$(EVAL_GUIDANCE) WEFT_EVAL_WORKFLOW=$(EVAL_WORKFLOW) WEFT_EVAL_REPEAT=$(EVAL_REPEAT) \
		WEFT_EVAL_REPORT=/repo/server/eval-report.md $(GO) test ./internal/eval -run TestLocalModels -count=1 -timeout 4h -v

.PHONY: test-llm-cloud
test-llm-cloud: ## Live provider conformance against CLOUD_URL/CLOUD_MODEL (key: WEFT_CLOUD_API_KEY in .env)
	@set -a; . ./.env; set +a; test -n "$$WEFT_CLOUD_API_KEY" || { echo "set WEFT_CLOUD_API_KEY in .env"; exit 2; }; \
		WEFT_TEST_OPENAI_URL="$(CLOUD_URL)" WEFT_TEST_OPENAI_MODEL="$(CLOUD_MODEL)" WEFT_TEST_OPENAI_KEY="$$WEFT_CLOUD_API_KEY" \
		$(GO) test ./internal/llm/conformance -run TestOpenAICompatibleLive -count=1 -v

.PHONY: test-llm-gemini
test-llm-gemini: ## Live conformance of the native Gemini plugin against the Gemini API with CLOUD_MODEL (key: WEFT_CLOUD_API_KEY in .env)
	@set -a; . ./.env; set +a; test -n "$$WEFT_CLOUD_API_KEY" || { echo "set WEFT_CLOUD_API_KEY in .env"; exit 2; }; \
		WEFT_TEST_GEMINI_MODEL="$(CLOUD_MODEL)" WEFT_TEST_GEMINI_KEY="$$WEFT_CLOUD_API_KEY" \
		$(GO) test ./internal/llm/conformance -run TestGeminiLive -count=1 -v

.PHONY: eval-cloud
eval-cloud: ## Measure the native coding runtime with hosted models (CLOUD_MODEL=a,b EVAL_WORKFLOW=factory EVAL_REPEAT=3; key: WEFT_CLOUD_API_KEY in .env)
	@set -a; . ./.env; set +a; test -n "$$WEFT_CLOUD_API_KEY" || { echo "set WEFT_CLOUD_API_KEY in .env"; exit 2; }; \
		WEFT_EVAL_OPENAI_URL="$(CLOUD_URL)" WEFT_EVAL_OPENAI_KEY="$$WEFT_CLOUD_API_KEY" WEFT_EVAL_MODELS="$(CLOUD_MODEL)" \
		WEFT_EVAL_GUIDANCE="$(EVAL_GUIDANCE)" WEFT_EVAL_WORKFLOW="$(EVAL_WORKFLOW)" WEFT_EVAL_REPEAT="$(EVAL_REPEAT)" WEFT_EVAL_REPORT=/repo/server/eval-report.md \
		$(GO) test ./internal/eval -run TestCloudModels -count=1 -timeout 4h -v

.PHONY: test-e2e-providers
test-e2e-providers: ## Real Eino and browser provider journey (host Go, pnpm and Chromium)
	cd agents/eino && go test -tags e2e ./cmd/provider-fixture
	cd server && go test -tags e2e ./cmd/weft-provider-e2e
	cd web && pnpm run test:e2e:providers

.PHONY: test-preview
test-preview: ## Real sandbox preview gateway, HTTP client and lifecycle checks
	./scripts/test-preview.sh

.PHONY: test-workspace-journal
test-workspace-journal: ## Kernel process/transient/offline journal tests in the dedicated Linux daemon
	./scripts/test-workspace-journal.sh

.PHONY: build-native
build-native: ## Build the current host's native bundle without Docker; does not initialize or start it
	./scripts/build-native.sh

.PHONY: test-native-browser
test-native-browser: ## Chromium against a disposable production native profile; no Docker required
	./scripts/test-native-browser.sh

.PHONY: test-native-recovery
test-native-recovery: ## Restart and restore a disposable current-version profile (host Go and Git)
	cd server && go test -count=1 -tags nativerecovery -run "^TestNativeProfileRecovery$$" ./internal/localinstall

.PHONY: eval-chat
eval-chat: ## Exercise conversational Chat evals against isolated local fixtures
	$(GO) test -count=1 -v ./internal/api -run '^TestChatEval'

.PHONY: eval-chat-codex
eval-chat-codex: ## Run Chat evals with the host Codex CLI and its ChatGPT login
	./scripts/eval-chat-codex.sh
