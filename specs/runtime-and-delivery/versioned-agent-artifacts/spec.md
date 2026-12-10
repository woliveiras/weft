---
id: RUN-011
title: Versioned Agent Artifacts
summary: Let agents publish non-code results as versioned artifacts with provenance, optional review and freshness, through the tool gateway.
status: planned
scope: [artifact tools in the tool gateway, artifact store, artifact events, artifact read and review API, Artifacts console view]
risk: medium
risk_domains: [data persistence, untrusted content, authorization, event volume, storage growth]
reversibility: Additive. Artifact tools require explicit grants, so existing graphs are unaffected. Stop granting the tools and hide the view; stored artifacts remain readable until removed by a later maintenance decision.
change_surfaces: [server/internal/tools, server/internal/storage, server/internal/domain, server/internal/engine, server/internal/graph, server/internal/api, server/internal/events, web/src]
contracts: [artifact.publish / artifact.read / artifact.list tool schemas, artifact capabilities and the names grant axis, ToolGrant in schemas/graph.schema.json, artifact.* event payloads in schemas/event.schema.json, artifact read and review API in api/openapi.yaml, Store interface and conformance suite]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation.
navigation: [specs/README.md, specs/runtime-and-delivery/versioned-agent-artifacts/matrix.md]
documentation: Update docs/tool-permissions.md, docs/events.md, docs/api.md, docs/domain-model.md, docs/database-schema.md, docs/task-authorization.md and docs/delegation.md, and add a console feature guide, with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [TASK-004, TASK-006, RUN-002, RUN-003, ENV-002]
---

# Versioned Agent Artifacts

Give agents a governed place to deliver results that are not code: a triage
report, a weekly summary, a dependency analysis, a comparison, an evaluation
report. Each result is an artifact with immutable versions. Every version
records which agent, execution and model produced it. An operator can review
a version before other agents treat it as current. An artifact that a
scheduled node keeps up to date shows whether it is still being maintained.

## Current behavior

Agents can leave results in four places today. None of them is a versioned
deliverable.

- **Messages.** `emit` publishes a message on a channel. Message history is
  kept, but a message is an event in a flow, not a document that later
  versions replace. [Execution model](../../../docs/execution-model.md).
- **Narration.** `agent.output` events carry model text, at most 8,000
  characters per event. [Event catalogue](../../../docs/events.md).
- **Node memory.** `state_get` and `state_set` store values of up to 1 MiB
  per key, shared by the replicas of a node. Values have no versions, no
  provenance and no console view. [Tool permissions](../../../docs/tool-permissions.md#platform-tools-no-grant-needed).
- **Workspace files.** Agents with `filesystem.write` can write files.
  Viewers can read them through the bounded, read-only workspace inspection
  (ENV-002). A file has no version history, no producer and no review state,
  and agents of the same graph can overwrite or delete it.
  [Product contracts](../../../docs/product-contracts.md).

Nothing tells an operator that a report produced every Monday stopped being
produced, or lets one agent read the last reviewed version of another
agent's result.

## Behavior and invariants

### Artifacts and versions

- An artifact has a stable identity made of its namespace (D-02) and a name.
  A name is one or more lowercase segments of letters, digits, `-` and `_`,
  separated by `/`, at most 128 characters (for example
  `triage/weekly-summary`). An artifact also has a title, and each version has
  a short summary.
- The namespace never reuses identity across a deletion. Graph IDs are
  derived from names and can be reused after a graph is deleted
  ([domain model](../../../docs/domain-model.md)), so a namespace tied to a
  graph uses an immutable instance identity, or the artifacts of a deleted
  graph are closed with it (D-02). A new graph with the name of a deleted
  one never reads, appends to or inherits bindings of the old artifacts.
- A version is immutable after it is stored. Versions of an artifact are
  numbered from 1 without gaps. Two publications of the same artifact that
  race are stored as two consecutive versions; neither is lost and neither
  overwrites the other.
- Each version records its content, media type, size, SHA-256 of the
  content, the publisher's note and its provenance: graph ID, graph instance
  identity and graph version, node, replica, execution ID, run ID, trace ID,
  the model reference (`provider`/`name`) when the publisher is a native
  agent, the actor and the time. Provenance is written by the gateway from
  the calling execution. The agent cannot set or override it.
- Content is text in one of the accepted media types: `text/markdown`,
  `text/plain`, `text/csv` and `application/json` (D-05). JSON content must
  parse. A version that exceeds the size limit (D-03) is refused, never
  truncated.

### Publication through the gateway

- Agents publish only through the tool `artifact.publish`, which requires the
  capability `artifact.publish`. Agents read only through `artifact.list` and
  `artifact.read`, which require the capability `artifact.read`.
- Artifact tools are **explicit grant only**, like the checkpoint tools in
  the [tool gateway](../../../docs/tool-permissions.md): the wildcards `*`
  and `artifact.*` never match them, so a node never sees an artifact tool's
  schema unless it holds an exact grant.
- Every artifact grant carries a new constraint axis `names`: globs over
  artifact names. Graph validation rejects an artifact grant without a
  non-empty `names` axis, so no grant can mean "every artifact".
  `artifact.list` returns only artifacts whose names match the axis; names
  and titles outside it are never returned. `requiresApproval` and
  `rateLimit` apply as for any tool.
- Native agents and external runtimes (through the runtime callback) reach
  the same tools through the same gateway, with the same checks. Delegated
  children cannot use artifact tools in this increment (see Exclusions).
- How each [task authorization](../../../docs/task-authorization.md) profile
  and consent mode treats artifact tools is decided in D-07. In every option,
  task authorization applies to artifact tools as to other tools.
- A publication either stores a complete version or stores nothing. A
  storage failure, a validation failure or a refusal returns an explicit
  tool error or denial to the agent and never reports success.
- Publication is idempotent within one execution: a repeated call with the
  same execution ID, name and content hash returns the version already
  stored instead of adding another, so a retried callback cannot duplicate a
  version. A new execution that publishes the same content, for example a
  retried turn, adds a new version.

### Content is untrusted data

- Artifact content is agent output and may contain text an attacker
  injected. It is stored and returned as data and is never executed.
  The console renders Markdown sanitized, with no raw HTML, scripts or
  remote resources. The raw content endpoint serves the stored bytes as
  `text/plain; charset=utf-8` with a deny-all Content Security Policy, like
  workspace file content today; the stored media type is returned as
  metadata.
- Events, logs, metrics and approvals never contain artifact content.
  `artifact.publish` describes its arguments to the gateway's existing
  argument describer, so `tool.invoked`, `tool.completed`, `tool.denied` and
  the detail of a tool approval (and therefore `approval.requested`) record
  the name, size, media type and content hash instead of the body. What an
  approver can open to read the body before deciding is D-06. Metrics use
  bounded labels (tool and outcome); artifact names, graph IDs and node IDs
  never appear as metric labels.

### Review and the current version

- Each version has a review state. Which states exist and whether review is
  required is decided in D-01. In every option, an artifact's **current
  version** is the highest-numbered version that does not wait for review
  and was not rejected.
- `artifact.read` returns the current version by default, with its number
  and the number of the latest version. When newer versions wait for review,
  the result says so, so an agent never treats an unreviewed version as
  current without being told. Reading a specific version number is allowed
  and returns that version with its review state.
- Because gateway results are capped at 32 KiB, `artifact.read` accepts a
  byte `offset` and `limit`, and every result states the total size and
  whether it was truncated, so an agent can read a larger version in parts.
- A review decision is recorded with the decider, the time and an optional
  comment, and does not change the version's content.

### Freshness of maintained artifacts

- An artifact may be **maintained by** a node, never by a single replica.
  The first publication from a node in `scheduled` loop mode binds the
  artifact to that node unless the graph declares otherwise (D-04).
  Publications from `once`, `continuous` and `event` nodes leave the artifact
  unbound.
- A bound artifact has a freshness state: `current` while its maintaining
  node is running and the most recent schedule-started turn of that node,
  across its replicas, succeeded; `stale` when the node is paused or stopped,
  its graph is stopped, failed or deleted, the node was removed from the
  graph, or that most recent schedule-started turn failed. Extra turns
  started by operator messages do not change freshness. D-04 decides whether
  time since the last publication also makes it stale. The console shows the
  state and the reason.
- Freshness is derived from graph, node and execution state already in the
  store. Computing it never changes graph state, schedules or executions.

### Reading, review and lifecycle through the API and console

- Viewers can list artifacts, read versions, compare two text versions and
  follow provenance links to the execution, the run and the trace. Operators
  decide reviews. Admins can delete and restore artifacts. Roles are the
  existing global roles; per-graph authorization is out of scope (see
  Exclusions).
- Deletion is logical. A deleted artifact is hidden from `artifact.list` and
  from default console lists, `artifact.read` reports it as not found, and
  publication to it is refused with an explicit error until an admin
  restores it. Versions are retained. Restoring makes the same versions
  readable again.
- Mutations through the API (review decisions, delete, restore) use
  optimistic concurrency like other revisioned resources: a stale
  expectation returns a conflict, never a lost update.
- Artifacts, versions and review decisions are stored through the `Store`
  interface and behave identically on SQLite, PostgreSQL and the filesystem
  store, including after a restart. Schema changes are additive.

### Events

- Publication, review, deletion and restoration emit `artifact.published`,
  `artifact.reviewed`, `artifact.deleted` and `artifact.restored` events with
  the artifact identity, version number, hash, size, media type, review
  state, actor and trace context. They contain no content.
- The stored version is the durable record. Event publication follows the
  existing best-effort rule of the [event catalogue](../../../docs/events.md):
  if appending the event fails, the version and decisions stay stored, and
  the failure is logged once with the execution or request identifier.

## Acceptance criteria

### AC-001 — Explicit, name-scoped grants

A node without an exact artifact grant does not see the artifact tools, and a
call to one is denied with `tool.denied`. The wildcards `*` and `artifact.*`
never grant an artifact tool. A graph whose artifact grant has no `names`
axis, or an empty one, fails validation. A node with a matching grant can
publish or read; a name outside the axis is denied, and `artifact.list`
returns only matching names. External runtimes are subject to the same
checks. `requiresApproval` and `rateLimit` on an artifact grant behave as
for other tools.

### AC-002 — Immutable versions with provenance

Each successful publication stores a new version numbered one above the
previous, with content, media type, size, SHA-256, note and the provenance
fields listed above, taken from the calling execution. Concurrent
publications from two replicas to the same artifact produce two consecutive
versions with no gap and no overwrite. A repeated call with the same
execution ID, name and hash returns the existing version. A stored version
cannot be modified through any tool or API.

### AC-003 — Validation and failure without partial results

An invalid name, an unaccepted media type, JSON that does not parse, or
content over the size limit is refused with an explicit error, and no
version is stored. When the store fails during publication, the agent
receives a tool error, no partial version is visible after recovery, and the
failure is recorded with the execution ID. A version published by a turn
that later fails stays stored with that execution as its provenance.

### AC-004 — Content treated as untrusted data

Content containing HTML, scripts, Markdown links to remote images and a
distinctive marker string is stored unchanged. The console renders it
without executing scripts or loading remote resources. The raw content
response is `text/plain; charset=utf-8` with `nosniff` and a deny-all CSP.
The marker string is absent from `tool.invoked`, `tool.completed`,
`tool.denied`, `approval.requested`, `artifact.*` events, logs and metrics,
which carry only the name, size, media type and hash.

### AC-005 — Review and the current version

With review applied as decided in D-01, a version waiting for review is not
the current version. `artifact.read` without a version number returns the
latest version that does not wait for review and was not rejected, and
reports that a newer version is waiting. Approving the waiting version makes
it current; rejecting it leaves the previous current version in place. The
decision records the decider, time and comment.

### AC-006 — Freshness of maintained artifacts

An artifact published by a `scheduled` node is bound to the node and shown
as `current` while the node runs and its most recent schedule-started turn
succeeded. Pausing or stopping the node, stopping, failing or deleting the
graph, removing the node, or a failed schedule-started turn shows it as
`stale` with the reason. An operator-started extra turn does not change the
state. Resuming the node and a successful schedule-started turn return it to
`current`. Computing the state does not change any graph or execution.

### AC-007 — Agents read artifacts under grants

A node with an `artifact.read` grant matching the name can list artifacts and
read the current version or a specific version. A version larger than the
result cap is read in parts with `offset` and `limit`, and each result
states the total size and whether it was truncated. A node without the grant
does not see the tools and is denied. A deleted artifact is reported as not
found to agents.

### AC-008 — API and console

Viewers can list artifacts, see each artifact's current and latest version,
review state and freshness, open any version, compare two text versions and
follow links to the producing execution, run and trace. Operators can decide
reviews. Admins can delete and restore. A caller without the required role is
refused. A stale optimistic-concurrency expectation on a review, delete or
restore returns a conflict.

### AC-009 — Durability, portability and compatibility

The store conformance suite covers artifacts, versions, review decisions,
deletion and restoration on SQLite, PostgreSQL and the filesystem store.
After a restart, the same artifacts, versions, states and freshness inputs
are returned. A new graph created with the name of a deleted graph does not
see the deleted graph's artifacts. Existing graphs, emit, `agent.output`,
node memory and workspace inspection behave unchanged.

### AC-010 — Logical deletion and restore

Deleting an artifact hides it from lists and agent reads and refuses new
publications to it with an explicit error. Its versions are retained.
Restoring it makes the same versions and current version readable again and
allows publication.

### AC-011 — Artifact events

Publication, review, deletion and restoration each emit their event with the
fields listed above and no content, validated by the event schema. When the
event append fails, the operation still succeeds, the stored state is
unchanged, and the failure is logged once with its identifier.

## Open decisions

### D-01 — Review model (AC-005)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| No review state; every version is current on publication. Operators can still require a blocking tool approval with `requiresApproval`. | Simplest. Reuses existing approvals. | A blocking approval stalls a scheduled loop until someone answers. No way to let a version be read by humans but not consumed by agents. |
| Non-blocking review per artifact or per grant: versions are stored as `pending` and become current only when an operator accepts them; publication returns immediately. | Scheduled loops keep running. Agents keep consuming the last accepted version, as operators expect. | New review state and queue in the console; pending versions can accumulate. |
| Both: review is off by default and opt-in per grant (`review: required`), and `requiresApproval` stays available for blocking cases. | Covers both needs without changing the default. | Two mechanisms to explain. |

Recommendation: the third option. Decide also whether a pending version
expires.

### D-02 — Namespace and scope (identity, AC-008, AC-009)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| Graph instance: artifacts belong to an immutable identity assigned when the graph is first created, not to the reusable graph ID. | Matches workspaces, state namespaces and current authorization, and survives name reuse. | Adds an instance identity to graph records. |
| Graph ID, with the graph's artifacts deleted logically when the graph is deleted. | No new identity. | Deleting a graph hides its history; restoring the artifacts of a reused name is ambiguous. |
| Registered project (TASK-008), falling back to the graph instance for graphs without a project. | Matches how operators think about delivery. | Graphs and tasks must carry a project reference consistently; two scopes to explain. |

Recommendation: graph instance, with a cross-graph read only by explicit
grant if a later need appears.

### D-03 — Limits and retention (AC-003, AC-009)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| Fixed caps: for example 1 MiB per version and 128 versions per artifact, failing explicitly when full, as the 128-revision cap of managed skills does. | Bounded growth, predictable. | A maintained artifact published hourly fills its history in under six days. |
| Configurable caps with a pruning policy that keeps the current version, every reviewed version and the newest N. | Fits long-running maintained artifacts. | Pruning is destructive and needs its own audit and consent rules. |

Decide whether content is stored inline in the store or in a separate
content-addressed blob table.

### D-04 — Freshness rule (AC-006)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| State-based only, as written above. | Exact, derived from existing state, no clock tuning. | A node that runs successfully but stops publishing the artifact still shows `current`. |
| Also time-based: stale after K missed schedule intervals without a publication. | Catches a node that no longer publishes. | Needs the node's schedule to compute intervals; cron schedules make "missed" harder to define. |

Decide also whether a graph can bind an artifact explicitly in its document
(for example `maintains: [triage/weekly-summary]`) instead of binding on
first publication.

### D-05 — Content types (data format)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| Text only: Markdown, plain text, CSV, JSON. | Safe to render, diffable, small. | Charts, PDFs and images cannot be delivered. |
| Text plus images (PNG, JPEG) served as attachments of a version. | Charts and screenshots become possible. | Larger storage, image rendering risks, harder diff. |

### D-06 — What an approver sees (AC-004)

Applies when a grant sets `requiresApproval` on `artifact.publish`. The
approval detail carries metadata only.

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| Metadata only: name, title, size, media type and hash. | Nothing new to store or authorize. | The approver decides without reading the content. |
| Staged content: the pending body is held server-side for the life of the approval and the approval links to a viewer-protected preview. | Informed decisions. | A new staged-content record with expiry, cleanup and access rules. |

### D-07 — Task authorization classification (TASK-006)

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| `artifact.read` proceeds in Assisted and Automatic; `artifact.publish` asks in Manual and Assisted and proceeds in Automatic. Legacy consent modes treat both as "other tools" (ask). | Mirrors how Assisted treats reads and outbound changes. | A task in Assisted asks before each publication. |
| Both proceed in Assisted and Automatic; only Manual asks. | Fewer interruptions; artifacts are internal and reviewable. | Publication without a person in Assisted. |

Note that any "ask" in a scheduled, unattended context stalls the loop,
which interacts with D-01.

## Explicit exclusions

- Code delivery, pushes and pull requests (RUN-005).
- Use of artifact tools by delegated children. Children have no durable
  memory or message emission and inherit only paths, commands, hosts,
  approval and rate limits ([delegation](../../../docs/delegation.md)); a
  later increment can allow it by inheriting `names` and recording the
  parent and child identities in provenance.
- User uploads, user editing of artifacts, and editing of workspace files.
- Publishing artifacts to external systems (Confluence, Notion, issue
  trackers). Agents can do that through MCP tools under INT-005.
- Per-graph, per-project or per-artifact access control. Roles stay global
  until production sign-in and finer authorization exist (PROD-01). When
  they do, an agent acting for a person should reach only what both its
  grants and that person's rights allow; that rule belongs to the future
  authorization specification.
- Full-text search across artifacts, question answering over artifacts, and
  automatic extraction of dates or tasks from content.
- Hard deletion and pruning, unless D-03 adopts a pruning policy.
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- Two replicas of a cluster publish the same artifact in the same instant:
  two consecutive versions, ordered by commit (AC-002).
- A runtime callback for `artifact.publish` is retried after a connection
  error: the idempotency key returns the stored version (AC-002).
- A turn publishes, then fails: the version stays; its provenance points to
  the failed execution, and freshness follows the turn outcome (AC-003,
  AC-006).
- A scheduled node is renamed in a new graph version: the old binding no
  longer matches a node, so the artifact shows `stale` with the reason
  "node removed" until the renamed node publishes and binds it (AC-006).
- A graph is deleted and a new graph is created with the same name: the new
  graph starts with no artifacts and no bindings (AC-009, D-02).
- The instance crashes during publication: after restart, the full version
  exists or no version exists. The event may be missing under the
  best-effort rule (AC-003, AC-011).
- An agent puts a secret it read into an artifact: the artifact stores it,
  as a workspace file would. With `docker` isolation, agents never receive
  Weft's own provider keys or SCM tokens. With `process` isolation, an
  unrestricted shell can read the platform's environment
  ([security model](../../../docs/security.md)), so such a secret could be
  published. Redaction of arbitrary secrets is not promised.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md). Record the approved options and
  update the conditional oracles before writing tests.
- Reconcile [tool permissions](../../../docs/tool-permissions.md),
  [events](../../../docs/events.md), [API](../../../docs/api.md),
  [domain model](../../../docs/domain-model.md),
  [database schema](../../../docs/database-schema.md),
  [task authorization](../../../docs/task-authorization.md) and
  [delegation](../../../docs/delegation.md), the graph and event JSON
  schemas and the OpenAPI document, and add a console feature guide, on
  delivery.
