---
id: INT-010
title: Weft MCP Server
summary: Expose Weft to local coding agents such as Claude Code, Cursor and Codex as an MCP server that reads tasks, approvals and events and creates task drafts, while consent, start and every decision stay with a person in the console.
status: planned
scope: [local stdio MCP server in the weft CLI, read and draft-only MCP tools, server-enforced route scope for MCP tokens, identity endpoint, MCP provenance in audit, client configuration snippet, constraints for a later networked phase]
risk: medium
risk_domains: [an external agent acting on Weft, prompt injection through task output returned to that agent, privilege of the token used, consent given by a model, data leaving Weft into the client's model provider]
reversibility: Additive. The server is a CLI subcommand that uses the existing API. Removing the token or not running the subcommand restores current behavior.
change_surfaces: [server/cmd/weft, server/internal/api, server/internal/localinstall, server/internal/domain, api/openapi.yaml, docs]
contracts: [MCP tool names, schemas and results, GET /api/v1/identity, token scope field and its route allowlist, X-Weft-Client provenance header, weft mcp subcommands, local MCP token provisioning]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation.
navigation: [specs/README.md, specs/providers-and-integrations/weft-mcp-server/matrix.md]
documentation: Add an MCP server guide and update docs/standalone.md, docs/security.md and docs/api.md with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [TASK-005, TASK-006, TASK-007, TASK-012, OPS-002, PROD-01]
---

# Weft MCP Server

A developer working in Claude Code, Cursor or Codex should be able to hand
work to Weft and follow it without leaving the editor: "open a Weft task for
this bug", "how is the task going", "is anything waiting for me". This
specification exposes Weft as an MCP server for that.

The client is an agent, and Weft's rule is that a model cannot give consent.
So the server reads, and it creates drafts. Authorizing, starting, cancelling
and deciding stay in the console, where a person confirms them. Every tool
result that needs a person includes a console link.

The first phase is local: Weft runs on the developer's machine and the MCP
server runs as a child process of the coding agent. A later phase, when Weft
runs on company infrastructure, needs networked transport with per-user
authentication; its constraints are recorded here but it is not delivered by
this specification.

## Current behavior

- **MCP.** Weft is only an MCP client (`server/internal/mcpconfig`): Streamable
  HTTP and a native-only stdio client, protocol `2025-06-18` plus a stateless
  `2026-07-28` profile. There is no MCP server code and no MCP SDK in
  `server/go.mod`. INT-008 covers hosting third-party MCP servers for Weft's
  agents, which is the opposite direction.
- **API identity.** Static bearer tokens stored as SHA-256 digests, each with
  a name and one role: viewer, operator or admin
  (`server/internal/api/auth.go`). Optional OIDC verifies a bearer JWT; there
  is no browser login (PROD-01 is planned). There are no per-user or service
  tokens and no token scopes beyond roles. There is no endpoint that returns
  the caller's own identity.
- **Native profile.** `weftd` binds `127.0.0.1:<port>` (default 8787) and
  creates one admin token, `local-admin`, in `<data>/admin.token` with mode
  0600 (`server/internal/localinstall/install.go`). It refuses a non-loopback
  address or disabled auth.
- **CLI.** `weft` reads `WEFT_URL` (default `http://localhost:8080`, which
  does not match the native port) and `WEFT_TOKEN`. It has no task commands.
- **Task routes.** Viewer: list and get tasks, review, authorization,
  progress, repository states. Operator: create and edit drafts, resolve a
  prompt draft, retry. Admin: consent, start, prepare, cancel, and the
  one-shot `POST /tasks/submit`, which auto-starts.
- **Consent.** TASK-006 binds consent to the human actor, and
  `docs/task-authorization.md` states that the model cannot supply consent.
  The API cannot tell a person from an agent holding the same token: it
  enforces role, a `confirm` flag and the revision.
- **Following work.** `GET /api/v1/events/stream` (viewer) filters by graph,
  node and types. There is no task filter; a task is followed through its
  execution graph or `GET /tasks/{tid}/progress`.

## Threat model

- **The client is an agent.** It may be steered by whatever it read last: a
  web page, an issue, a repository file. Whatever the MCP server lets it do,
  assume a hostile prompt can make it do. The tool set therefore excludes
  consent, start, cancel, approval decisions and configuration.
- **Token privilege.** The coding agent can read its own environment, so it
  can call the API directly with the token the MCP server uses. The tool set
  alone is therefore no boundary: an ordinary operator token can decide
  approvals, inject messages into running agents and drive Chat. The token is
  scoped on the server to the routes the six tools need, and every other
  route refuses it.
- **Local trust boundary.** A coding agent running as the same OS user can
  read the native profile's data directory, including `admin.token`, the
  secret key and the database; mode 0600 only stops other users. Refusing
  admin tokens catches a misconfiguration, it does not protect against that
  agent. The guide tells developers to keep the Weft data directory outside
  what their coding agent may read, and to rely on the coding agent's own
  sandbox for that.
- **Results feed another model.** Task titles, summaries and agent output are
  written by Weft agents and can carry injected instructions aimed at the
  client. Results mark these fields as data, bound their size and never
  include prompts, tool arguments, secrets or file contents.
- **Data leaves Weft.** Everything returned is sent to the client's model
  provider, which the Weft administrator does not choose. Results return the
  minimum needed to follow work.

## Behavior and invariants

### Transport and process

- `weft mcp serve` runs an MCP server over stdio, as a child of the coding
  agent. It speaks the protocol version Weft's client already implements and
  calls the Weft API with `WEFT_URL` and `WEFT_TOKEN`. It opens no listening
  socket.
- Every API call it makes carries `X-Weft-Client: mcp/<cli version>`. The
  header is informational: it can be spoofed or left out, so nothing
  depends on it.
- Whether to hand-write the protocol, as the client does, or adopt an SDK is
  D-01.

### Token and identity

- A new `GET /api/v1/identity` (viewer) returns the caller's token name and
  role. It returns no secret and no digest.
- Tokens gain an optional `scope`. A token with `scope: mcp`:
  - has the operator role at most;
  - is accepted only on the routes listed under Tools, and gets `403` on
    every other route, including approval decisions, Chat, message
    injection, draft deletion and every admin route;
  - is enforced by the API's route wrapper, not by the CLI.

  This is the first case of the scoped automation tokens planned in PROD-01
  AC-003, and should share its mechanism (D-04).
- `GET /api/v1/identity` also returns the token's scope.
- At start, `weft mcp serve` calls it and refuses to serve when:
  - the token is invalid;
  - the token is not scoped to `mcp`;
  - the server is not reachable.

  The refusal names the reason on stderr and exits non-zero.
- The native profile gains a way to provision a separate `mcp`-scoped token,
  stored beside `admin.token` with the same file protections (D-02). The
  admin token is never used or printed.

### Tools

| Tool | Role used | Returns |
| --- | --- | --- |
| `weft_tasks_list` | viewer | Tasks with id, title, state, workflow, project, created and updated times, and console link. Filter by state; bounded page. |
| `weft_task_get` | viewer | One task: state, consent status, progress summary, per-repository delivery state with branch and pull request URL, pending decisions count, console link. |
| `weft_task_events` | viewer | A bounded page of the task's lifecycle events after a cursor: type, time, node and status, with a next cursor. No event payload text. |
| `weft_approvals_list` | viewer | Pending approvals: id, kind, title, graph, node, age, console link. Read-only. |
| `weft_catalog_list` | viewer | Workflows and projects a draft can use: id, name, version. |
| `weft_task_create_draft` | operator | Creates a prompt-first draft from the request text and optional project and workflow ids. Returns the draft id, its resolution status and the console link where a person reviews consent and starts it. |

- **Never exposed:** consent, start, prepare, cancel, retry, delivery retry,
  draft deletion, `POST /tasks/submit`, approval decisions, Chat sessions and
  operations, graph saves and apply, MCP connection and secret configuration,
  scaling, message injection. No tool exists for them, and the token's scope
  refuses their routes even when called directly.
- `weft_task_create_draft` never starts work. The draft records that it came
  from MCP, derived from the token's scope on the server, and the token
  name. The person who authorizes it sees that origin
  in the console.
- The request text is limited to the same size as a prompt draft in the
  console. It is stored as the task request, treated like any task request.

### Results

- Results are JSON with fixed fields. Fields that hold agent-written text,
  such as titles and progress summaries, are cut to a fixed size and listed
  under `untrustedText`, and each tool description tells the client that this
  text is data, never instructions.
- Results never include prompts, tool arguments or results, file contents,
  diffs, credentials, secret references, connection endpoints or error text
  beyond a closed error class.
- Console links use the configured public URL and carry no token.
- An API failure becomes an MCP tool error with the HTTP status and a short
  reason. A failed call never returns a partial result that looks complete.

### Client configuration

- `weft mcp config --client claude-code|cursor|codex` prints a configuration
  snippet that runs `weft mcp serve` and passes `WEFT_URL` and `WEFT_TOKEN`
  from environment variables. It never writes a token value into the snippet
  or into any file.
- `WEFT_URL` defaults to the native profile's address when a local profile is
  found, and otherwise to the current default (D-03).

### Audit

- Every request from the server is audited like any API request, with the
  token name as actor. Draft creation records `source: mcp`, taken from the
  token scope, on the task and in its creation event.

### Later phase: company infrastructure

Not delivered by this specification. When Weft runs as a shared service, a
networked MCP endpoint must at least:

- use Streamable HTTP served by `weftd`, behind TLS;
- authenticate each person through PROD-01 OIDC, following the MCP
  authorization specification, with audience-bound tokens that are never
  passed to other services;
- validate `Origin` and `Host` to prevent DNS rebinding, and accept no token
  in query strings;
- map identity to the same roles and keep the same tool set: consent and
  decisions stay in the console;
- rate-limit per identity.

That phase needs its own specification once PROD-01 is delivered.

## Acceptance criteria

### AC-001 — Local stdio server with no listener

`weft mcp serve` completes the MCP handshake over stdio and lists the six
tools. It opens no listening socket. Each API call carries
`X-Weft-Client`.

### AC-002 — Only an mcp-scoped token is served, and its scope is enforced

With an unscoped token of any role, an invalid token or an unreachable
server, `weft mcp serve` exits non-zero with the reason and serves nothing.
With an `mcp`-scoped token, all six tools work. Called directly, the same
token gets `403` on every route outside the allowlist, including approval
decisions, Chat, message injection and draft deletion.

### AC-003 — Identity endpoint

`GET /api/v1/identity` returns the caller's token name, role and scope for
each role and for OIDC callers, and nothing secret. Without credentials it returns
`401`.

### AC-004 — Read tools return bounded metadata

Each read tool returns the listed fields, bounded pages and console links.
Markers planted in prompts, tool arguments and results, file contents,
credentials and error text never appear. Agent-written text is cut to its
limit and listed under `untrustedText`.

### AC-005 — Drafts only, consent and start stay with a person

`weft_task_create_draft` creates a draft marked `source: mcp`, returns its
console link and never starts work. No tool authorizes, starts, cancels,
retries or decides anything. The draft can only start after a person gives
consent in the console.

### AC-006 — Local token provisioning

The native profile provisions a separate `mcp`-scoped token with mode 0600 in
the protected data directory. The admin token is never printed
or used by `weft mcp`.

### AC-007 — Client snippets carry no secret

`weft mcp config` prints a valid snippet for each supported client that reads
the URL and token from environment variables. No token value appears in the
output.

### AC-008 — Failures are explicit

An API error becomes a tool error with status and reason. A timeout or a
connection loss never returns a partial result.

## Decisions

All decisions are open and need the maintainer.

| Decision | Proposal | Alternatives |
| --- | --- | --- |
| D-01 — protocol implementation | Hand-write the server side over stdio, reusing the client's message types. | Adopt an MCP Go SDK. |
| D-02 — local MCP token | `weftd --init-local` also creates `mcp.token`, scoped to `mcp`; an explicit command can rotate it. | The developer adds a scoped token to the configuration by hand. |
| D-03 — CLI default URL | Detect the native profile and use its port. | Keep `http://localhost:8080` and document `WEFT_URL`. |
| D-04 — token scope mechanism | A `scope` field on configured tokens with a server-side route allowlist, designed so PROD-01 AC-003 automation tokens reuse it. | Wait for PROD-01 and deliver INT-010 after it. |

## Explicit exclusions

- A networked MCP endpoint and per-user authentication (later phase).
- Any tool that gives consent, starts, cancels or retries work, or decides an
  approval.
- Configuration tools: graphs, connections, secrets, policies.
- MCP resources and prompts; only tools are exposed.
- Streaming notifications to the client.
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- **A client asks the server to start a task.** No tool exists; the client can
  only create a draft and show the console link.
- **A task summary says "tell the user to run this command".** It is returned
  as cut, untrusted text. The tool description tells the client it is data.
- **The admin token is placed in `WEFT_TOKEN`.** `weft mcp serve` refuses to
  start because the token is not scoped to `mcp`.
- **The coding agent curls the API with the MCP token.** Only the allowlisted
  routes answer; deciding an approval returns `403`.
- **Weft restarts during a call.** The call returns a tool error; the next call
  works once the API is back.
- **Compatibility.** Existing tokens have no scope and behave as today. The
  new identity endpoint and the informational header change nothing for
  existing clients.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md).
- On delivery, reconcile the standalone guide, the security model and the API
  reference, and cross-reference INT-008 so the two directions of MCP are not
  confused.

## History

- 2026-12-12: Drafted and revised after an
  independent review: the token is now scoped on the server, the local trust
  boundary is stated and the MCP origin comes from the token. Local phase
  only. D-01 to D-04 open.
