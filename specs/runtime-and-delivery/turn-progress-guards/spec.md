---
id: RUN-012
title: Turn Progress Guards
summary: Stop turns that repeat the same tool call with the same result or keep failing, warn the agent first, and settle them without replaying the loop.
status: planned
scope: [per-execution progress tracking on the turn's tool invocation path, guard refusal and notice wire format, turn settlement for guard stops, guard events and metrics, Runs execution detail, evaluation reports]
risk: medium
risk_domains: [false positives on legitimate work, retry and dead-letter semantics, compatibility with external runtimes, event volume]
reversibility: Guards are additive and configurable. Turning them off restores current behavior; existing turn limits, budgets and retry policy are unchanged when no guard fires.
change_surfaces: [server/internal/engine, server/internal/tools, server/internal/runtime, server/internal/runtime/native, server/internal/api, server/internal/graph, server/internal/domain, server/internal/observability, server/internal/eval, schemas, web/src/components]
contracts: [tool result returned to runtimes, runtime callback tool response and error codes in docs/runtime-protocol.md, schemas/turn.schema.json, execution.failed payload, guard event payload, graph node limits in schemas/graph.schema.json, execution read API]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation.
navigation: [specs/README.md, specs/runtime-and-delivery/turn-progress-guards/matrix.md]
documentation: Update docs/execution-model.md, docs/events.md, docs/tool-permissions.md, docs/runtime-protocol.md, docs/native-coding-runtime.md and docs/api.md with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [RUN-002, RUN-003, RUN-004, TASK-004]
---

# Turn Progress Guards

Detect a turn that is not making progress and stop it early, with a reason an
operator can act on. Two patterns are covered:

- the agent repeats the same tool call and gets the same result;
- its tool calls keep failing.

The agent is warned before it is stopped. A stopped turn is settled so the
same loop does not run again on redelivery.

## Current behavior

A turn is bounded only by counts and time:

| Limit | Where | Default |
| --- | --- | --- |
| Model rounds per turn | native runtime `MaxRounds` (not a node field) | 40, raised to `maxToolCalls + 1` |
| Tool calls per turn | `limits.maxToolCalls` | 50 |
| Turn duration | `limits.turnTimeout` | 30 minutes |
| Tokens per turn | `limits.maxTokens` | none |
| Spend | budgets (INT-004) | configured |

Sources: [execution model](../../../docs/execution-model.md) and
[graph schema](../../../schemas/graph.schema.json).

A runtime error, a timeout or `retry: true` nacks the inputs with exponential
back-off. The inputs are dead-lettered after `maxDeliver` attempts.

A turn result with `signal: "blocked"` is handled differently. Any runtime can
send it; native agents send it through `finish`. The execution fails with
signal blocked, and the inputs are acknowledged. The turn completes the
replica, which stops instead of taking new work
([event catalogue](../../../docs/events.md)).

Every tool call goes through the turn's per-execution invocation path. That
path serializes calls, counts them against `maxToolCalls` and then calls the
shared tool gateway. Three callers use it:

- native agents;
- external runtimes, through the callback API;
- delegated children, each with its own invocation path and execution ID.

The gateway returns tool failures as `{isError: true}` so the model can
recover. Refusals come back as errors. The native runtime turns errors into
text for the model. The callback API maps them to HTTP status codes:

| Refusal | Status |
| --- | --- |
| Denied or rejected | 403 |
| Unknown tool | 404 |
| Rate-limited | 429 |
| Anything else | 500 |

See [tool permissions](../../../docs/tool-permissions.md) and the
[runtime protocol](../../../docs/runtime-protocol.md).

Nothing tracks whether the agent keeps making the same call or keeps failing.
An agent stuck on one call runs until it exhausts its tool calls, rounds or
turn time. The resulting error ("used every model round", a timeout) does not
say what repeated. The redelivered input can run the same loop again, up to
`maxDeliver` times.

## Behavior and invariants

### What is tracked

- Tracking lives on the per-execution tool invocation path, not in the shared
  gateway. It covers native agents, external runtime callbacks and delegated
  children, and each execution has its own state. Calls on that path are
  already serialized, so parallel tool calls from one model round are counted
  in the order they run.
- State exists only while the execution runs. It is discarded when the
  execution ends and is never persisted. It holds only names, hashes, kinds
  and counts, never tool arguments or results in clear text.
- A call's **call key** is the tool name plus a hash of its canonical
  arguments. Key order and whitespace do not matter.
- A call's **outcome** depends on how the call ended:
  - For a call that ran, it is a hash of the full content the tool produced
    (before the 32 KiB result cap and before any coercion note is added),
    the `isError` flag and a hash of `data` when present.
  - For a refused call, it is the refusal kind and message.

  Two calls are **identical** when they have the same call key and the same
  outcome.
- Running the same command after a change that alters its result gives a
  different outcome, so it does not count as a repetition.
- Only calls on the invocation path are tracked. The native runtime handles
  some calls itself (`emit`, `state_get`, `state_set`, `plan.update`,
  `finish`, `guidance.load`), and those are not tracked (see Exclusions).
- A call refused because the `maxToolCalls` budget is spent, or because the
  turn already yielded, is not tracked. These refusals are part of the
  existing limits.

### Repetition guard

- After a call runs or is refused, the guard counts how many times its call
  key has produced that same outcome within the tracking window: the last
  `repeatWindow` tracked calls of the execution (default 10, D-02).
  Starting at the warning threshold, every identical call carries a notice
  until the stop threshold. The notice tells the agent the call returned the
  same result as before and that it should change its approach.
- Before a call runs, the guard checks its call key. If that key's most recent
  outcome has already been seen `stop - 1` times in the window, the call does
  not run. The guard refuses it with `no_progress` and the execution is
  stopped by the repetition guard.
  - The decision is made before running, so a call with side effects is not
    repeated once more just to prove it repeats.
  - A call whose outcome changes every time is never stopped by this guard.
- Defaults: a warning on the third and fourth identical calls, and the fifth
  is refused without running.

### Consecutive failure guard

- These count as failures (D-04):
  - a call that ran and returned `isError`, including a tool preparation
    failure;
  - a call that was denied;
  - a call that named an unknown tool;
  - a call with arguments that are not a JSON object;
  - a call a person rejected.

  A rate-limited call is neither a failure nor a success: it leaves the count
  unchanged, because rate-limit buckets are shared per graph and node.
- A call that ran without `isError` resets the count.
- When the count reaches the warning threshold, the failing call carries a
  notice. When it reaches the stop threshold, the execution is stopped by the
  failure guard. The call that reaches the threshold has already run, and its
  result is returned as usual.
- Defaults: a warning at 5 consecutive failures, and a stop at 8.

### After a stop

- Once either guard stops an execution, every later call in that execution is
  refused with `no_progress` without running.
- The engine records the guard stop in the turn's state. It then cancels the
  turn with a dedicated guard cause, so neither runtime keeps spending model
  tokens until `turnTimeout`. The native runtime may also stop as soon as it
  sees the `no_progress` refusal.

### Refusal and notice wire format

- `no_progress` is a new refusal kind of its own. It is not a kind of denial.
  - The native runtime shows it to the model as text naming the guard.
  - The callback API returns it with its own HTTP status and the error code
    `no_progress` and HTTP status 409 (D-03).
- The native runtime appends a notice to the tool result text the model sees.
- External runtimes get the notice in a separate optional `notice` field of
  the callback response, so existing external agents keep working:
  - On a successful response, `content` stays byte-for-byte what the gateway
    returned.
  - On a refused call, the notice goes in the error body's details.
- A notice names the guard, the tool and the count. It never repeats tool
  arguments or results.

### Settlement of a stopped turn

- The engine checks for the guard stop after the runtime returns. The check
  runs before the timeout, killed and runtime error paths, because a stop
  that ends by cancellation would otherwise be recorded as `cancelled` or as
  a timeout.
- A guard-stopped turn ends with execution status `failed` and a guard record.
  The record contains:
  - the guard (`repetition` or `failures`);
  - the tool of the last counted call;
  - the count;
  - the thresholds in effect;
  - the call-key hash.

  It never contains the canonical arguments.
- The result an external runtime reports after a guard stop does not change
  the outcome.
- Precedence:
  - An operator cancel or an execution-control stop that comes before the
    guard stop keeps its current outcome.
  - A guard stop that comes first wins over the cancellation, timeout or
    error that follows from it.
  - A yielded turn refuses further calls today, so a guard cannot fire after
    a yield.
- A stopped turn is settled, not retried (D-01). Its inputs are not nacked
  for an automatic retry:
  - Where the broker keeps dead letters, the inputs are dead-lettered at
    once, with the guard as the reason, and the replica keeps running and
    takes new work. An operator inspects or replays them through existing
    dead-letter handling.
  - Where the broker adapter only counts dead letters, the inputs are
    acknowledged and the replica completes, as for a declared blocker.

  In both cases, the same loop does not run again without an operator
  action.
- No downstream emits are published for a stopped turn, just as for a
  declared blocker.
- Existing limits keep applying. If `maxToolCalls`, the runtime round limit,
  `turnTimeout`, `maxTokens` or a budget is reached first, the turn ends
  exactly as it does today.

### Delegated children

- A delegated child already fails on its first refusal, its first `isError`,
  a truncated result or a yield, and it is capped at 16 tool calls. Only the
  repetition guard can therefore fire in a child, on identical successful
  results.
- The child's notice is appended to the tool message the child model sees.
  A child stop ends the delegation. The parent receives the usual generic
  delegation error, which counts as one failed call for the parent's failure
  guard. The child stop does not stop the parent by itself.

### Configuration

- Each node can set these fields under `limits` (D-02, D-03):

  | Field | Default | Meaning |
  | --- | --- | --- |
  | `repeatWarnAt` | 3 | Identical call that first carries a notice |
  | `repeatStopAt` | 5 | Identical call that is refused |
  | `repeatWindow` | 10 | Tracked calls the repetition guard looks back over |
  | `failureWarnAt` | 5 | Consecutive failure that carries a notice |
  | `failureStopAt` | 8 | Consecutive failure that stops the turn |

- A stop field set to `0` turns that guard off; its warning field is then
  ignored. Turning a guard off is an ordinary graph edit and needs no extra
  role.
- Validation returns a field error when:
  - a value is negative;
  - a warning threshold is 0, or at or above its stop threshold, while the
    guard is on;
  - `repeatWindow` is below `repeatStopAt` while the repetition guard is on.

### Observability

- Each warning and each stop emits a guard event. The event includes the
  graph, node, replica, execution, guard, action (`warn` or `stop`), tool,
  count and trace context. It contains no tool arguments or results.
- A metric counts guard actions. Its only labels are the guard and the action,
  which are bounded. Graph, node, execution and tool names are not labels.
- The Runs execution detail shows the guard, the count and the tool. It links
  to the counted `tool.invoked`, `tool.completed` and `tool.denied` events of
  the execution.
- Activity shows a stopped turn with its guard reason.
- Evaluation reports (RUN-004) count guard warnings and stops per case and
  model, alongside `toolCalls`, `toolErrors`, `contextOps` and tokens.

## Acceptance criteria

### AC-001 — Identical-call fingerprint

These pairs of calls are identical:

- same tool, same arguments in any key order or whitespace, same full content.

These pairs are not identical:

- different arguments;
- content that differs anywhere, including after 32 KiB;
- different `isError` or `data`;
- one call ran and the other was refused;
- different refusals.

Tracking is independent per execution for native, external and
delegated-child executions. It is discarded when the execution ends and holds
no clear-text arguments or results.

### AC-002 — Repetition warning and stop

With default thresholds:

- the first four identical calls run;
- the third and fourth carry a notice;
- the fifth is refused with `no_progress` without running, and the turn ends.

A sequence that alternates edits and test runs with changing results never
triggers the guard. Neither does a sequence where the test output differs only
after 32 KiB.

### AC-003 — Consecutive failure stop

With default thresholds:

- the fifth consecutive failing call carries a notice;
- the eighth consecutive failure stops the turn;
- any later call in that execution is refused with `no_progress`.

A person's rejection counts as a failure. A rate-limited call leaves the count
unchanged. One call that runs without `isError` resets the count. So seven
failures, then a success, then seven more failures do not stop the turn.

### AC-004 — Refusal and notices without breaking external runtimes

The native model sees notices and the `no_progress` refusal as text.

An external runtime:

- receives a successful response with a separate `notice` field and a
  `content` byte-for-byte equal to what the gateway returned;
- receives a refused call's notice in the error details;
- receives `no_progress` with its own status and error code, distinct from
  `forbidden`.

Notices contain the guard, the tool name and the count, and no arguments or
results.

### AC-005 — Settlement without replaying the loop

A guard-stopped turn ends with status `failed`. It is not recorded as
cancelled or timed out. It has a guard record with the guard, tool, count,
thresholds and call-key hash, and the record holds no canonical arguments.

The engine cancels the turn when the guard stops it, so an external runtime
does not run until `turnTimeout`. The inputs are not nacked for automatic
retry. Where the broker keeps dead letters, they are dead-lettered at once
and the replica keeps running; otherwise they are acknowledged and the
replica completes. No downstream emit is published. The same loop does not start again for those
inputs without an operator action.

The precedence rules for operator cancel, execution control, timeout and
yield hold.

### AC-006 — Existing limits and outcomes unchanged

A turn in which no guard fires behaves exactly as today. That includes its
limits, budgets, retries, dead letters and the `blocked` signal. When an
existing limit is reached before a guard threshold, the turn ends with the
existing outcome. A `maxToolCalls` refusal is not counted by either guard.

### AC-007 — Configuration and validation

The defaults in Configuration apply when a node sets nothing. A node can set
each field, and a stop field of `0` turns that guard off. Graph validation
returns a field error for a negative value, a zero warning threshold or one at
or above its stop threshold while the guard is on, and a `repeatWindow` below
`repeatStopAt`.

### AC-008 — Events, metrics, Runs and evaluation

- Each warning and each stop emits a guard event that carries the listed
  fields and no tool arguments or results, and is valid against the event
  schema.
- The guard metric uses only the guard and action labels.
- The Runs execution detail shows the guard record and links to the counted
  tool events.
- Evaluation reports include guard warnings and stops per case and model.

## Decisions

The maintainer decided D-01 to D-04 on 2026-12-10.

| Decision | Outcome | Alternatives not taken |
| --- | --- | --- |
| D-01 — settlement (AC-005) | Dead-letter the inputs at once and keep the replica running where the broker keeps dead letters. Otherwise, acknowledge the inputs and complete the replica, as for a declared blocker. | Always acknowledge and complete the replica; acknowledge and keep running; nack once with the guard record, then settle. |
| D-02 — repetition window (AC-002) | The last N tracked calls, configured by `repeatWindow` (default 10, at least `repeatStopAt`). | Consecutive identical calls only (misses A, B, A, B loops); the whole execution (re-reads after context elision would trip it). |
| D-03 — defaults, fields, wire status (AC-004, AC-007) | Repetition warns at 3 and stops at 5; failures warn at 5 and stop at 8. Fields `limits.repeatWarnAt`, `repeatStopAt`, `repeatWindow`, `failureWarnAt`, `failureStopAt`. Any graph editor can turn a guard off. `no_progress` returns HTTP 409. | Requiring an admin to turn a guard off. |
| D-04 — failures (AC-003) | Human rejections count as failures. Rate-limited calls neither count nor reset. | Counting both; counting neither. |

## Open decisions

### D-05 — Task settlement after a guard stop (AC-005)

Decide whether a task whose turn is stopped by a guard settles like a declared
blocker (the task waits for a person) or as a failed attempt under the task's
existing retry rules (TASK-004).

## Explicit exclusions

- A silence or stall guard (no model or tool progress for a period). Provider
  request timeouts and tool timeouts already bound most hangs. It can be
  specified separately if hung turns are observed.
- Calls the native runtime handles itself (`emit`, `state_get`, `state_set`,
  `plan.update`, `finish`, `guidance.load`).
- Detecting loops across executions, or across redeliveries other than through
  the settlement in D-01.
- Changing how a task settles when its turn is stopped by a guard; that is
  D-05.
- Changing the defaults of `maxToolCalls`, the runtime round limit,
  `turnTimeout`, `maxTokens` or budgets.
- Judging whether text output makes progress; only tool calls are tracked.
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- A tool returns content with a timestamp or random ID on every call. The
  hashes differ, so the repetition guard never fires for it. The failure guard
  still applies.
- A call is refused for exceeding a grant constraint, and the agent retries
  the same call. The third and fourth refusals carry a notice, and the fifth
  is refused with `no_progress` (AC-002).
- Two replicas of a node loop independently. Each execution has its own state.
- An external runtime ignores the `no_progress` refusal and reports success.
  The execution is still failed with the guard record.
- An operator cancels the execution after a guard stop. The guard outcome
  stands. If the cancel came first, the execution is cancelled.
- The instance crashes during a turn. The state is lost with the execution,
  and the existing interrupted-execution recovery applies.
- A guard event fails to append. The guard still acts, and the failure is
  logged once with the execution ID, following the best-effort event rule.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md). D-01 to D-04 are recorded;
  update the D-05 row once it is decided, before writing task tests.
- On delivery, reconcile:
  - the [execution model](../../../docs/execution-model.md);
  - [events](../../../docs/events.md);
  - [tool permissions](../../../docs/tool-permissions.md);
  - the [runtime protocol](../../../docs/runtime-protocol.md);
  - the [native runtime](../../../docs/native-coding-runtime.md);
  - the [API](../../../docs/api.md);
  - the graph, turn and event JSON schemas;
  - the OpenAPI document.

## History

- 2026-12-10: Drafted, revised after an independent review, and D-01 to D-04
  decided by the maintainer.
