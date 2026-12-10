# Weft

<img src="docs/brand/weft-lockup.svg" alt="Weft" height="56">

**An open-source, vendor-neutral Agent Factory.** Autonomous AI agents run as a
graph of continuously running loops, exchange work through durable queues, and
operate under enforced tool permissions — on a laptop, in a datacenter, or on
any cloud, with no dependency on a specific cloud provider, model vendor or
agent framework.

Weft combines pluggable brokers, storage and model providers with a
framework-agnostic runtime protocol, durable message delivery, observability,
and human approval gates. Release 1 is in progress; the
[specification index](specs/README.md) tracks delivered capabilities and
production blockers.

## Features

| Capability | How Weft provides it |
|---|---|
| **Conversational console** | Use Chat to inspect the installation, configure agents and workflows, review actions and follow tasks in the background. Each conversation retains its decisions and links to evidence. [Chat guide](docs/features/chat/README.md). |
| **Graph of agents** | Nodes are agents, edges are durable channels. Cycles (review → rework loops), parallel branches and **dynamic branching** (`when:` expressions, type filters, per-message `target`) are first-class. Graph documents are versioned YAML/JSON and can be edited while running. |
| **Visual graph editor** | Add and remove agents, connect channels, edit channel routing, arrange nodes, validate, save and discard changes from the canvas. YAML remains available for advanced graph settings. |
| **Agent loops** | Every node runs `once`, `continuous`, `scheduled` (cron / `@every`) or `event`-triggered (wait for work). Stop policies: `never`, `auto` (two-turn "no further work" handshake), `iterations`, `duration`, `idle`. |
| **Message passing** | One envelope `{id, type, source, target, payload, metadata}` with correlation/causation ids, hop counter and W3C trace context in metadata. |
| **Queue semantics** | `queue` (point-to-point, competing consumers), `topic` (pub-sub by name, wildcard subscriptions), `fanout` (copy per target node), `broadcast` (copy per replica). |
| **Clusters** | N replicas per node, fixed or **autoscaled** on backlog, isolated or **ring** communications. Replicas compete over the same queue. |
| **Tool permissions** | Default-deny capability grants (`filesystem.read`, `shell.exec`, `git.write`, `http.fetch`, …) narrowed by paths, commands, hosts and rate limits; optional per-tool human approval. Enforced in a gateway the agent cannot bypass. |
| **Isolation** | Local process execution (same OS permissions as the platform user), Docker sandbox per replica (no network by default), Kubernetes deployment; per-replica git worktrees. See [security by design](#security-by-design). |
| **Persistence & recovery** | Graphs, versions, executions, messages, approvals, state, events and leases are stored in SQLite / PostgreSQL / filesystem. Unacked messages are redelivered; a crashed instance's replicas are taken over when its leases expire. |
| **Pluggable everything** | Brokers: NATS JetStream (default), Redis Streams, RabbitMQ, Kafka, filesystem, memory. Storage: SQLite, PostgreSQL, filesystem. Models: Ollama, vLLM, OpenAI-compatible, Anthropic-compatible, OpenRouter, HuggingFace TGI, offline mock. Runtimes: native Go/Eino agents, echo and external agents using Runtime Protocol v1 in any language. |
| **Observability** | Prometheus metrics, OpenTelemetry traces that follow a message across agents and brokers, OTLP logs, Grafana dashboard and alerts, full message history with causal chains, live event stream, graph visualisation. |
| **Human in the loop** | Approval gates on channels, turns, outputs and tools; agents can ask a human a question; pause/resume of graphs and nodes; operator chat with running agents; message injection. |
| **Workspace inspection** | Browse graph workspaces and read agent-produced files in the console; user-side workspace editing and uploads are not exposed. |

## Security by design

Weft assumes that any agent can be steered by hostile input — a prompt
injection in a message, a fetched page, an issue or a repository file — and
places every enforcement point outside the agent: in the tool gateway, the
model gateway, the engine and the sandbox.

- **One gateway, default deny.** Every tool call, from native and external
  agents alike, passes through a single gateway. A node has no tools unless
  granted, the model only sees the schemas it was granted, and grants narrow
  the arguments themselves: paths, commands, hosts and repositories.
  [Tool permissions](docs/tool-permissions.md).
- **Agents never hold credentials.** Model provider keys and source-control
  tokens are encrypted and used only inside `weftd`. External runtimes reach
  tools and models through a per-turn token that expires with the turn.
- **Guarded code delivery.** Pushes run in Weft's own Git process, never from
  the agent: only task branches under a configured prefix, never the base
  branch, tags or forced updates, with repository hooks disabled. Opening a
  pull request waits for a person by default, and agents cannot write inside
  `.git`.
- **Isolated execution.** Docker sandboxes run with no network by default,
  all capabilities dropped, `no-new-privileges` and a non-root user, on a
  daemon dedicated to Weft. Outbound access follows host allowlists, with an
  SSRF guard at connection time.
  [Sandbox runtime](docs/sandbox-runtime.md).
- **Humans decide what matters.** Approval gates on tools, turns, channels and
  outputs. An unanswered approval is rejected when it times out, and the first
  decision wins.
- **Everything is auditable.** Every tool call, denial, approval and operator
  action is recorded with its actor and trace id.

Platform deployment and agent isolation are separate choices: commands execute
where `weftd` and its execution backend run. `process` isolation uses the
platform user's OS permissions and is not a sandbox, and Compose alone does not
isolate commands from the control-plane container; use `docker` for any node
that can run commands or write files. See
[isolation modes](docs/execution-model.md#8-isolation-modes) and the
[human review and preview gateway](docs/sandbox-runtime.md#human-review-and-application-previews)
used for browser validation. The [security model](docs/security.md) lists the
controls, the threat model and the
[known gaps](docs/security.md#known-gaps-honest-list).

## Quickstart

Choose an installation path:

- [Docker Compose](docs/getting-started.md#1-start-the-platform): bootstrap
  credentials, start the services and open the console. On macOS, see
  [Colima setup](docs/getting-started.md#macos-setup-with-colima) if needed.
- [Native bundle](docs/standalone.md#initial-native-bundle): build, initialize
  a private profile and run without Docker.

Example workflows are initially stopped. Follow the
[model setup](docs/getting-started.md#3-use-a-real-model) before running real
work, or explicitly enable the development mock for synthetic runs.
The console opens on Chat. Select a provider under **Models → Chat model** for natural-language requests, or type `/inspect` to explore the installation. The left navigation also opens Tasks, Projects, Workflows and Approvals directly. [Console navigation](docs/interface-navigation.md).

## Architecture

The engine reconciles desired state from storage, leases replicas, and routes
messages through durable queues. Runtimes reach tools and models through the
control plane's gateways. See the [architecture overview](docs/architecture.md)
and [C4 diagrams](docs/diagrams/c4.md) for component boundaries and deployment views.

## Repository layout

See the [repository map](docs/folder-structure.md) for the Go server, React
console, Go agent SDK, example agents, deployment files and specifications.

## Documentation

- [Documentation index](docs/README.md) — guides and references grouped by task
- [Contributing](CONTRIBUTING.md) — toolchains, development and validation
- [Specification index](specs/README.md) — acceptance criteria, status and evidence
- [Architecture decisions](docs/adr/README.md) — decisions and their rationale

## Status and limitations

See the [architecture limitations](docs/architecture.md#7-known-limitations-and-roadmap)
for runtime boundaries and the [production readiness specifications](specs/README.md#production-readiness)
for outstanding qualification. Historical test results describe their recorded
revision and environment; they do not establish readiness for every deployment.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE). Weft is an
independent open-source project.
