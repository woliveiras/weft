---
id: OPS-004
title: Factory Health Report
summary: Let a scheduled native Weft agent read aggregated installation health through explicit read-only tools and publish a weekly report, holding no tool that writes configuration or sends data out.
status: planned
scope: [explicit-grant-only factory read tools, closed error classification, allowlist for nodes that hold factory grants, reference weekly report workflow, report output, audit of factory reads]
risk: medium
risk_domains: [installation-wide data exposure to an agent, data sent to the configured model provider, exfiltration through combined tools or downstream nodes, prompt injection through stored names and error text, cost of a recurring agent]
reversibility: The tools are additive and explicit-grant-only. Removing the grants or deleting the reference workflow restores current behavior; no stored data or contracts of existing features change.
change_surfaces: [server/internal/tools, server/internal/app, server/internal/activity, server/internal/cost, server/internal/storage, server/internal/graph, server/internal/mcpconfig, server/internal/trigger, server/internal/agentcatalog, examples/graphs, docs]
contracts: [factory tool names, capabilities, schemas and results, error class enumeration, graph validation errors for factory grants, reference workflow definition]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation.
navigation: [specs/README.md, specs/installation-and-operations/factory-health-report/matrix.md]
documentation: Update docs/tool-permissions.md, docs/security.md, docs/features/activity-and-runs and docs/features/workflows with the approved behavior when delivered, and add a factory report guide.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [TASK-004, INT-004, INT-005, RUN-006, OPS-003]
---

# Factory Health Report

First phase of a factory supervisor. A scheduled native Weft agent reads
aggregated health data about the installation and publishes a weekly report
for operators. The report observes and recommends in prose. It never changes
configuration.

Proposals that an administrator can review and apply are a later phase and
are excluded here.

## Current behavior

- **Scheduling.** A node can run on a schedule. `loop.mode: scheduled` takes
  a cron expression or an `@every` duration. The first turn runs when the
  graph starts, and later turns run on each scheduled time. A turn runs even
  with no input.

  The next run time is kept in memory, so a restart runs a turn at start and
  missed runs are not caught up.

  Scheduled agents cannot run inside tasks, which accept only `once` and
  `event` agents. A scheduled workflow is started directly.
- **Agent tools.** Graph agents have no tool that reads installation health.
  `environment.status` reads only the agent's own graph environment.

  Chat reads tasks, spend and checkpoints under the caller's API role. Those
  read tools are tied to the API identity, not to the tool gateway.
- **Authorization.** An agent principal has no role, and agent authorization
  is grant matching only. Viewer, operator and admin apply to API users.
  Saving a graph requires the admin role.

  Explicit-grant-only tools (checkpoints, `git.publish`, PR comments) match
  only a grant that names the tool or its capability exactly. Wildcards never
  match them.
- **Data that exists server-side:**
  - **Activity health** (24 hours or 7 days). Per workflow and agent, it gives
    runs, finished, succeeded, failed and cancelled counts, the failure rate,
    duration percentiles, usage, cost, top errors and the last run or
    failure. It reads a bounded number of executions and flags truncation.

    Its error groups use a shared diagnostic summary. That summary redacts
    credentials, ids, paths and URLs, but keeps up to 200 characters of the
    first line of free text.
  - **Spend** by calendar month (UTC). It reads `cost.recorded` events
    oldest-first and stops after 100,000 records, so on a busy installation
    the newest records are the ones dropped. Spend is attributed to a
    workflow only through task labels. Activity separately sums cost over its
    window, newest-first, with its own cap.
  - **Dead letters**: message history with the `dead_lettered` status, and
    `message.dead_lettered` events.
  - **Integrations**: budgets, MCP connection status and last test, and
    trigger state with last run, next run and a free-text last error.
  - **Tool audit events** (`tool.invoked`, `tool.completed`, `tool.denied`)
    with graph, node, execution, tool and outcome. Event queries filter by
    sequence, not by time.
- **Evaluation reports** are files written by local runs. The server does not
  store them.

## Threat model

- The agent that reads factory data also reads text other people control:
  workflow and node names, trigger and connection errors. That text can carry
  prompt injection. The node that reads factory data therefore holds no tool
  that can write or send data anywhere.
- Every factory result is sent to the model provider configured for the
  agent. An administrator choosing that provider accepts that exposure, as for
  any agent.
- What happens after the report leaves the reading node is configured by an
  administrator. A downstream node that receives the report can hold any
  tools; it receives only the aggregated data described here.

## Behavior and invariants

### Factory read tools

- A new family of read-only tools returns aggregated installation data:

  | Tool | Returns |
  | --- | --- |
  | `factory.health` | Per workflow and agent: runs, succeeded, failed and cancelled counts, the failure rate, duration percentiles, the cost and error classes with counts. Also dead-lettered messages per workflow and agent, references to the last run and the last failure, and the executions truncation flag. |
  | `factory.spend` | Spend for the window by workflow and by provider and model, with currency, record count and truncation flag. A new aggregation reads `cost.recorded` newest-first, stops at the window start and keeps a record cap (D-03). A graph started directly is attributed by its graph ID; a task by its source workflow label. |
  | `factory.grants` | For each saved workflow agent (task copies excluded): each grant and, for that grant, the calls in the window and the last call time. A wildcard or capability grant counts the calls of every tool it matched. Also a truncation flag. |
  | `factory.integrations` | MCP connection status, last test time and error class; trigger state with last run, next run and error class; budgets with use and warning state. MCP endpoints and credentials are never returned. |

- The window parameter is `24h` or `7d`, and the default is `7d`. The window
  ends when the call is made. Every result states its window bounds in UTC.
- **Registration.** Each factory tool's capability equals its name. The tools
  are explicit-grant-only, so only a grant naming the tool matches it.
  Saving a graph is admin-only, so only an administrator can give an agent
  factory access.
- **Where they run.**
  - Factory tools run only for agents whose runtime is `native`. A graph that
    grants them to a node with another runtime fails validation, because an
    external runtime is an arbitrary process with its own network.
  - A call from a task execution (the principal has a task ID) is refused.
- **Read-only.** The tools never change configuration, never start or stop
  work, and never call providers, connections or trackers.

### What results may contain

- Results contain only:
  - identifiers and display names;
  - statuses, counts, durations and timestamps;
  - money in micro-units;
  - error classes.
- Results never contain:
  - prompts, model output or narration;
  - tool arguments or results;
  - issue, pull request or message content;
  - credentials, secret references or endpoints;
  - any error text.
- **Error classes.** A new classifier maps every error to a closed set of
  classes:

  | Class | Meaning |
  | --- | --- |
  | `timeout` | The work or call ran out of time |
  | `rate_limited` | A rate limit refused the call |
  | `budget` | A budget stopped the work |
  | `denied` | A permission check refused the call |
  | `rejected` | A person rejected the call |
  | `provider` | The model provider failed |
  | `tool` | A tool failed |
  | `connection` | A connection or tracker failed |
  | `cancelled` | Someone cancelled the work |
  | `interrupted` | The work was cut off, for example by a restart |
  | `other` | Anything the classifier cannot place |

  Executions, triggers and MCP connections all use this classifier. No error
  text, not even the Activity diagnostic summary, is returned.
- Display names are returned as data. The reference instructions say that
  names are labels, never instructions.
- **Bounds.** Each section is capped and says when it was cut. Reads of the
  event log stop at the window start and at a stated record cap, and set the
  truncation flag when they hit it. A result is valid JSON that fits within
  the gateway's configured result cap minus a fixed margin, so the gateway
  never truncates it.

### Allowlist for a node that holds factory grants

- A node that grants any `factory.*` tool may hold only:
  - `factory.*` tools;
  - the native platform tools `emit`, `state_get`, `state_set` and `finish`.

  Graph validation rejects any other grant on that node, with no override,
  so new tools are excluded by default (D-02).
- With `delegation.request` excluded, a factory node cannot start delegated
  children, and children never receive factory tools.

### Reference workflow

- Weft ships `examples/graphs/factory-report.yaml`. An administrator applies
  it with `weft apply` or through Chat, then starts it. It contains one native
  agent:
  - `loop.mode: scheduled` with `schedule: "0 8 * * 1"` (Mondays at 08:00 in
    the server's time zone);
  - exact grants on the four factory tools and nothing else;
  - a token limit and a recommended per-workflow budget;
  - instructions that treat every value in a result as data, ask for findings
    with their evidence, and require ending with `finish` and a summary.
- The report has fixed sections:
  - the window and data freshness, including any truncation;
  - what failed or dead-lettered most;
  - spend and its largest contributors;
  - grants not used in the window;
  - integrations that need attention;
  - suggestions in prose.

  Each finding cites run references or counts from the results.
- **Duplicates.** Reports are keyed by ISO week (UTC). The agent records the
  last reported week with `state_set`. When a restart runs a turn in a week
  already reported, the instructions tell it to finish without a new report.
  This is agent behavior, not an engine guarantee: a duplicate costs one run
  and changes nothing.

### Report output

- The report is the `finish` summary. It becomes the execution summary, shown
  in Runs and Activity (D-01). The engine cuts summaries at 4,000 bytes, so
  the reference instructions keep the report within that bound.
- The reference workflow declares no channel. To forward the report, an
  administrator adds a channel from the agent to a consumer node. Otherwise an
  emit has no route.
- When RUN-011 versioned artifacts are delivered, the reference workflow will
  also publish the report as an artifact, with history and freshness. This
  specification does not wait for RUN-011 (D-01).

### Observability

- Factory calls go through the gateway and are audited like other tool calls.
  Their arguments are only the window. Results are not recorded.
- `tool_invocations_total` counts factory calls under the existing labels.
- A factory read that fails returns a tool error with a reason. It never
  returns a partial result that looks complete. Examples are a store failure
  or an invalid window.

## Acceptance criteria

### AC-001 — Explicit, admin-granted, native-only factory tools

The four factory tools run only with a grant that names the tool. A wildcard
grant never matches them, and neither does a grant naming another capability.
Saving that graph requires the admin role. A graph that grants them to a
non-native node fails validation. A call from a task execution is refused.

### AC-002 — Aggregated metadata and closed error classes

Results contain only identifiers, names, statuses, counts, durations,
timestamps, micro-unit money and error classes from the closed set. Markers
planted in the following places never appear in a result:

- prompts and narration;
- tool arguments and results;
- issue text;
- credentials;
- execution, trigger and connection error messages;
- MCP endpoints.

An unknown error maps to `other`.

### AC-003 — Health and dead letters over a window

For `24h` and `7d`, `factory.health` returns the listed fields per workflow
and agent, plus dead-lettered messages per workflow and agent. The shared
fields match Activity health for the same window: runs, succeeded, failed,
cancelled, cost and last run. The executions truncation flag is carried
through. An invalid window is refused.

### AC-004 — Spend over the window

`factory.spend` returns spend for the window by workflow and by provider and
model, with currency, record count and truncation flag. Direct runs are
attributed by graph ID and task runs by their source workflow. When the cap
is hit, the oldest records in the window are the ones left out.

### AC-005 — Grant usage

For every saved workflow agent, `factory.grants` lists each grant with its
call count and last call time in the window. A wildcard counts every tool it
matched. A grant with no calls shows zero. Task copies are excluded. When the
read cap is hit, the result is flagged as truncated.

### AC-006 — Integrations status

`factory.integrations` returns:

- MCP connection status, last test time and error class;
- trigger state, last and next run, and error class;
- budgets with use and warning state.

MCP endpoints, credentials and error text never appear.

### AC-007 — Allowlist beside factory reads

Graph validation returns a field error for a node that grants a `factory.*`
tool together with any tool outside the allowlist. The error names that tool.
A node with only factory tools and the native platform tools saves.

### AC-008 — Reference weekly workflow and report

The reference workflow saves through `weft apply` and runs on its schedule.
Each run ends with `finish` and a report that:

- has the fixed sections;
- cites evidence for each finding;
- fits within 4,000 bytes.

With a scripted provider, a restart in a week already reported reads the
stored week and finishes without a report.

### AC-009 — Bounds and failures

Each section is capped and says when it was cut. Event-log reads stop at the
window start or the record cap and flag truncation. The whole result is valid
JSON within the configured gateway cap minus the margin. A store failure
returns a tool error with a reason and no partial result.

### AC-010 — Audit and metrics

Each factory call emits the usual tool audit events, which carry the window
argument and no results. Each call is counted in `tool_invocations_total`.

## Decisions

The maintainer decided D-01 to D-03 on 2026-12-10.

| Decision | Outcome | Alternatives not taken |
| --- | --- | --- |
| D-01 — where the report lands (AC-008) | The execution summary now. A RUN-011 artifact is added once artifacts are delivered. | Waiting for RUN-011 and publishing only as an artifact. |
| D-02 — allowlist strictness (AC-007) | Reject any tool outside the allowlist at validation, with no override. | A warning with administrator confirmation. |
| D-03 — spend source (AC-004) | A new aggregation over `cost.recorded`: newest-first, stopping at the window start, with a record cap and truncation flag. | Reusing Activity's window cost; the monthly report only. |

## Explicit exclusions

- Proposals that can be reviewed and applied, automatic application and undo.
  These are later phases.
- Execution retry counts. Weft records no retry count per input today, so
  dead letters and failures stand in for them.
- Evaluation reports, which the server does not store.
- Turn progress guard data (RUN-012) until that specification is delivered.
  `factory.health` adds guard stops then.
- Notifications by email, chat or other channels.
- Per-node spend.
- Giving an agent a role or API credentials.
- Catching up scheduled runs missed while the server was down.
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- **No executions in the window.** Every section is empty and says so, and
  the report states that there was no activity.
- **Cap reached** on spend, grants or executions. The result is flagged as
  truncated, and the report says its numbers are partial.
- **A trigger's last error contains issue text.** The result carries only its
  error class.
- **A workflow display name contains instruction-like text.** It is returned
  as data. The reference instructions treat names as labels.
- **Older events have been removed by retention.** Grant usage counts only
  the events that remain, and the result states the oldest event it read.
- **The report workflow fails or exceeds its budget.** It shows in Activity
  like any workflow, and the next week's report lists the failure.
- **An administrator adds `http.fetch` to the report agent, or switches it to
  an external runtime.** The graph save fails with the allowlist or runtime
  error.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md). D-01 to D-03 are recorded.
- On delivery, reconcile:
  - [tool permissions](../../../docs/tool-permissions.md);
  - [security](../../../docs/security.md);
  - the Activity and Runs and the Workflows feature guides;
  - graph validation messages;
  - the reference workflow.

## History

- 2026-12-10: Drafted, revised after an independent review, and D-01 to D-03
  decided by the maintainer.
