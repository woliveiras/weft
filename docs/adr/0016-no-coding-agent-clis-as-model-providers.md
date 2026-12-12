# 0016 — Do not use coding-agent CLIs as model providers

**Status:** Accepted

## Context

Developers often have a coding-agent CLI installed and signed in on their
machine, such as Claude Code, Codex, Gemini CLI or OpenCode. A recurring idea
is to let a Weft agent use one of those CLIs as its model provider. The CLI
would run in non-interactive mode and return text, while Weft's own agents
kept doing the work through the tool gateway. The appeal is to reuse the
developer's subscription instead of configuring an API key.

The model behind these CLIs runs in the vendor's cloud, so this changes how
calls are authenticated and billed, not where inference happens. Local
inference is already available through Ollama, vLLM and LM Studio.

These CLIs are agents, not model clients. Each one ships its own shell,
file-editing and network tools, and runs them on the host where it is
started. Every prompt Weft sends contains material that can be hostile: issue
text, fetched pages, repository files and other agents' output. If a CLI
receives such a prompt with any of its tools still enabled, it can run
commands on the host, outside the sandbox and outside the tool gateway.

## Decision

Weft does not support coding-agent CLIs as model providers, in any isolation
mode. Model calls go through provider adapters that speak a model API
directly, behind the model gateway.

## Consequences

- Every tool call made on behalf of a Weft agent stays inside the default-deny
  gateway ([ADR 0005](0005-default-deny-tool-gateway.md)) and the agent's
  sandbox ([ADR 0009](0009-dedicated-sandbox-daemon.md),
  [ADR 0011](0011-execution-boundaries.md)). No second agent with its own
  tools sits behind the model interface.
- Developers who want to avoid per-call API billing use local inference or a
  provider adapter. A subscription signed in to a CLI is not reused.
- This decision does not cover signing in to a vendor account to call its
  model API directly, without running a CLI. That would need its own
  decision, including a review of the vendor's terms.

## Alternatives

- **Disable the CLI's tools with command-line flags:** each CLI has its own
  flags, their meaning changes between versions, and an omission fails open on
  the host. Flags alone are not a security boundary.
- **Run the CLI in a dedicated container with no workspace, no tools and
  egress only to the vendor:** this closes the host risk but leaves a second
  agent behind the model interface. Weft would have to keep each CLI's tool
  surface locked down release after release. The adapter would also be weaker
  than a real provider:
  - no native tool calling, so tool calls travel as text;
  - the CLI's own system prompt competes with Weft's instructions;
  - every turn resends the whole conversation, which uses up subscription
    limits quickly;
  - usage and limits are only partly controlled, which weakens budgets;
  - a new process starts for every call.

  The cost of maintaining this boundary outweighs the benefit.
