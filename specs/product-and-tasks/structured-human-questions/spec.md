---
id: TASK-014
title: Structured Human Questions
summary: Let an agent ask a person a yes/no, single-choice or multiple-choice question through human.ask, validate every answer on the server, and return the same structured result on every runtime path.
status: planned
scope: [human.ask question kinds and options, server-side answer validation and limits, structured answer storage and result, Approvals, Chat, CLI and API answering, question expiry on interrupt, runtime callback parity]
risk: medium
risk_domains: [prompt injection through question text and option labels, answer forgery or silent approval, duplicate questions after restart, unauthorized callback questions, compatibility of existing free-text questions]
reversibility: Additive for the tool schema and the stored approval document. The stricter answer validation and the callback grant check change current behavior and are listed under compatibility.
change_surfaces: [server/internal/tools/builtin_human.go, server/internal/hitl, server/internal/domain/state.go, server/internal/engine, server/internal/api, server/internal/chat, server/cmd/weft, api/openapi.yaml, web/src/components/ApprovalsView.tsx, web/src/components/ChatPage.tsx, agents/eino/protocol, docs]
contracts: [human.ask schema and result, approval detail and response for the question kind, POST /api/v1/approvals/{aid}/approve body, approval.decided event data, Runtime Protocol v1 ask callback body and result, weft approve flags]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation.
navigation: [specs/README.md, specs/product-and-tasks/structured-human-questions/matrix.md]
documentation: Update docs/tool-permissions.md, docs/runtime-protocol.md, docs/state-machines.md, docs/features/approvals/README.md and api/openapi.yaml with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [TASK-004, TASK-006, TASK-012, RUN-003]
---

# Structured Human Questions

An agent that needs a decision from a person often has a closed set of
answers in mind: ship or rework, which of three approaches, which files to
include. Today it can only ask in free text and parse whatever comes back.
This specification adds closed question kinds to `human.ask`, so the person
picks from the options the agent offered and the agent receives an answer it
can trust structurally.

The person answers in the console, in Chat, through the CLI or through the
API. Notifications to external channels are excluded.

## Current behavior

- **Tool.** `human.ask` takes `{"question": string}` and nothing else
  (`server/internal/tools/builtin_human.go:19`). It creates an approval of
  kind `question` whose detail is `{"question": …}` and whose title is the
  question cut to 200 bytes. It blocks the turn until the approval is
  decided.
- **Result to the agent.** Two paths exist and disagree:
  - The gateway tool returns the answer, else the comment, else
    "(approved without a written answer)". A rejection or expiry returns a
    non-error "The operator declined to answer." (`builtin_human.go:61-75`).
  - The Runtime Protocol callback `POST /internal/v1/executions/{eid}/ask`
    calls `TurnEnv.AskHuman`, returns only the answer, and turns anything
    else into `409 no_answer` (`server/internal/api/internal.go:200-215`,
    `server/internal/engine/turn.go:967-986`).
- **Callback authorization.** The callback checks no `human.ask` grant. The
  per-turn token's scope covers questions for its replica
  (`docs/runtime-protocol.md:107`). The bundled Eino Developer uses it to ask
  "Reply with guidance or 'ship'" (`agents/eino/factory/developer.go:83`).
- **Answering.** `POST /api/v1/approvals/{aid}/{decision}` takes
  `{comment, answer}` strings, needs the operator role, and ignores a body
  that fails to decode (`server/internal/api/server.go:1153-1182`). Nothing
  validates the answer of a question: an approve with an empty answer is
  accepted. The console disables **Answer** while the textarea is blank
  (`web/src/components/ApprovalsView.tsx:183-194`); the CLI
  (`weft approve <id> --answer`) does not.
- **Limits.** Only Chat bounds the answer (1,200 bytes) and comment (600
  bytes) and rejects control characters and credential patterns
  (`server/internal/chat/approval_review.go`). The API and CLI accept any
  size up to the 8 MiB body cap.
- **Expiry.** `human.ask` sets no expiry, and the hitl default timeout is 0,
  "wait forever" (`server/internal/hitl/approvals.go:38`). A blocked ask ends
  only when the turn's context ends: the 30-minute turn timeout cancels it
  and marks the approval expired with `decidedBy: system:cancel`.
- **Restart.** On restart, running executions are marked interrupted and the
  broker redelivers their input. Only delegation approvals are expired on
  interrupt (`server/internal/engine/engine.go:295-305`). A pending question
  stays pending with no waiter: a late answer reaches no one, and the
  redelivered turn may ask the same question again.
- **Events.** `approval.requested` and `approval.decided` publish the whole
  approval, including the title (the question), the detail, the answer and
  the comment (`server/internal/hitl/approvals.go` `Create` and `decided`).
  Activity renders the title from these events
  (`web/src/components/describe.ts:54-56`).
- **Bundled client.** The Eino protocol client decodes only `{"answer"}`
  (`agents/eino/protocol/state.go:42-48`). The Developer treats an empty
  answer like "ship" and continues (`agents/eino/factory/developer.go:83-88`).
- **Ownership.** No specification owns approvals or questions. TASK-012's
  matrix lists deciding a `human.ask` request from Chat; TASK-004 links
  pending decisions from Activity.

## Threat model

- The question and the option labels are written by the agent. An agent
  steered by hostile input can phrase them to mislead the person, for
  example by labelling a destructive choice as harmless. The console and Chat
  show them as plain text, always next to the asking graph, node and
  execution, so the person can judge who is asking.
- The answer is written by a person but reaches the agent as input. A
  free-text answer can carry anything; a structured answer can only carry
  option ids the agent itself defined.
- A forged or silent answer would let work continue without a person. Every
  path that settles a question goes through one server-side validation, and
  nothing ever selects an option on the person's behalf: not a timeout, not
  Chat, not a default.

## Behavior and invariants

### Question kinds

- `human.ask` accepts an optional `kind`:

  | Kind | The person answers with | The agent receives |
  | --- | --- | --- |
  | `text` (default) | free text | the text |
  | `yes_no` | `yes` or `no` | the selected id |
  | `single_choice` | exactly one option | the selected id |
  | `multiple_choice` | between `minSelections` and `maxSelections` options | the selected ids, in option order |

- Omitting `kind` keeps today's free-text question, so existing agents and
  prompts keep working.
- `options` is required for `single_choice` and `multiple_choice` and
  refused for the other kinds. Each option is `{id, label}`:
  - 2 to 10 options;
  - `id` matches `^[a-z0-9][a-z0-9_-]{0,31}$` and is unique in the question;
  - `label` is 1 to 200 bytes of text without control characters, unique in
    the question.
- `yes_no` has the fixed options `yes` ("Yes") and `no` ("No"). The agent
  cannot rename or add to them.
- `multiple_choice` accepts `minSelections` (default 1) and `maxSelections`
  (default the number of options), with
  `1 ≤ minSelections ≤ maxSelections ≤ len(options)`. An approve with no
  selection is never valid; a person who wants none of the options rejects
  with a comment.
- The question is 1 to 2,000 bytes. An invalid question is a tool error
  that names the field. No approval is created for it.
- Every kind allows an optional comment from the person, bounded like Chat's
  comment (600 bytes). The comment is returned to the agent as a separate
  field and never replaces the answer.

### Stored question and answer

- The approval detail for a question becomes
  `{question, kind, options?, minSelections?, maxSelections?}`. The record is
  a JSON document, so no migration is needed. A detail with no `kind` is read
  as `text`.
- A decided question stores a structured `response`:
  `{"kind": "text", "text": …}` or
  `{"kind": "<choice kind>", "selected": [ids]}`.
- For compatibility, `answer` keeps a plain-text rendering: the text, or the
  selected labels joined by `, `. Readers that know `response` use it.

### One validation for every answering path

- The hitl decision for a `question` approval validates the answer once,
  server-side, for the API, CLI, Chat and console alike:
  - **approve** requires a valid response for the kind:
    - `text`: non-empty, at most 1,200 bytes, with the same character rules
      as Chat's `safeText` (`server/internal/chat/intent.go`);
    - `yes_no` and `single_choice`: exactly one known id;
    - `multiple_choice`: known, unique ids, with a count between the minimum
      and maximum.
  - **reject** carries no response; a comment is allowed.
  - An invalid decision returns `400` with the field at fault and leaves the
    approval pending. First-decision-wins is unchanged: a second decision
    returns `409`.
- Credential-pattern filtering, as in Chat, applies to free text and
  comments on every path (D-02). These limits apply to `question` approvals
  only. Message approvals keep using `answer` for an edited payload and keep
  their current limits.

### Result to the agent

- Both runtime paths, the gateway tool and the Runtime Protocol callback,
  return the same result:

  | Outcome | Result |
  | --- | --- |
  | answered | `{"status": "answered", "kind", "text"? , "selected"?, "labels"?, "comment"?}` |
  | rejected | `{"status": "declined", "comment"?}` |
  | expired, cancelled or interrupted | `{"status": "expired"}` |

- `labels` repeats the selected options' labels from the stored question, so
  the agent never has to trust the person's text to know what was chosen.
- The gateway tool returns these as a non-error result. The callback returns
  them with `200`; `409 no_answer` is retired (D-04).
- A client must read `status`. In the same change, the Eino protocol client
  returns an error for any status other than `answered`, and the Developer
  stops instead of continuing when its question is declined or expires.
  The Runtime Protocol guide states that an empty answer field never means
  consent.

### Expiry and restart

- `human.ask` accepts an optional `timeout` duration, bounded by the node's
  `turnTimeout`. An expired question returns `expired`. There is no
  `onTimeout: approve` for questions and no default option: a question never
  answers itself.
- When the engine interrupts an execution, it expires that execution's
  pending question approvals with `decidedBy: system:interrupt`. A late
  answer gets `409`, and the redelivered turn asks afresh. This closes the
  orphaned-question gap (D-03).
- Question expiry, on timeout or interrupt, uses a path that can only expire.
  It does not reuse `Approvals.Expire`, which honors `onTimeout: approve`, and
  a question's detail never carries `onTimeout`.

### Callback authorization

- The Runtime Protocol ask callback requires the replica's grants to include
  `human.ask`, like the gateway path (D-01). A replica without the grant gets
  `403`, and the denial is audited as `tool.denied`.
- The bundled Eino Developer and the example graphs that use it gain an
  explicit `human.ask` grant in the same change.

### Answering surfaces

- **Console.** The approval card renders the question as plain text and the
  options as radio buttons (`yes_no`, `single_choice`) or checkboxes
  (`multiple_choice`), with the selection bounds stated. **Answer** stays
  disabled until the selection is valid. A decided card shows the selected
  labels and the comment. Option labels are never rendered as Markdown or
  HTML.
- **Chat.** The decision card shows the options. Chat may propose a selection
  from the conversation, but the person confirms it through the existing
  reviewed decision flow; Chat never settles a question without that
  confirmation. An ambiguous request asks the person to pick instead of
  guessing.
- **CLI.**
  - `weft approvals` adds the question kind to its listing.
  - `weft approvals show <id>` prints the question, kind, options with their
    ids, and the selection bounds.
  - `weft approve <id> --select <id> [--select <id> …]` answers a choice
    question; `--answer` stays for `text`. A mismatched flag is refused by the
    server, not guessed by the CLI.
- **API.** The approve body accepts `selected: [ids]` alongside `answer` and
  `comment`. The OpenAPI document describes the question detail and the
  response.

### Events and observability

- For question approvals, events stop carrying the whole approval:
  - `approval.requested` carries the kind, the option ids and a fixed title,
    "Question from <node>", instead of the question text and labels;
  - `approval.decided` carries the kind and the selected ids, not the
    free-text answer or comment.

  Activity keeps working because it renders the event title. The console
  reads the question itself from the approval, under the caller's role.
  Other approval kinds keep their current event data.
- `tool_invocations_total` counts `human.ask` as today. Validation failures
  are counted by an existing approval error counter or a new
  `approval_decision_rejected_total{reason}` with a closed reason set (D-02).

## Acceptance criteria

### AC-001 — Question kinds and options are validated at ask time

`human.ask` accepts `text`, `yes_no`, `single_choice` and `multiple_choice`.
A question without `kind` behaves as `text`. Missing, extra, duplicate,
malformed or out-of-bound options, selection bounds or question sizes return
a tool error naming the field, and no approval is created.

### AC-002 — Every answering path is validated on the server

For each kind, an approve with an invalid response, from the API, the CLI or
Chat, returns `400` naming the field and leaves the approval pending. An
approve with a valid response settles it. A reject with a response is
refused. An empty free-text answer is refused. Oversized text and comments,
control characters and credential patterns are refused on every path.

### AC-003 — Structured storage with a compatible plain-text answer

A decided question stores the structured response and a plain-text `answer`
rendering. An approval created before this change, with only `question` in
its detail, is listed, shown and answered as `text`.

### AC-004 — Same result on both runtime paths

For each outcome (answered, declined, expired) the gateway tool and the
Runtime Protocol callback return the same result body. The agent receives
the selected ids and their stored labels, and the comment separately.

### AC-005 — No question answers itself

An expired question returns `expired`. No option is selected by a timeout,
by Chat without confirmation, or by any default. `onTimeout: approve` is
refused for questions.

### AC-006 — Interrupted executions expire their questions

When an execution is interrupted, its pending questions become `expired` with
`decidedBy: system:interrupt`. A later decision returns `409`. The
redelivered turn creates a new question.

### AC-007 — Callback questions require the grant

The ask callback from a replica without a `human.ask` grant returns `403` and
emits `tool.denied`. With the grant, it behaves as AC-004. The bundled Eino
Developer and its example graphs hold the grant.

### AC-008 — Console, Chat and CLI answer every kind

The console renders each kind with the right control and disables **Answer**
until the selection is valid. Chat shows the options and requires
confirmation of any proposed selection. `weft approvals show` prints the
options and their ids, and `weft approve --select` answers choice questions.
Labels and questions render as plain text everywhere.

### AC-009 — Events carry ids, not text

`approval.requested` and `approval.decided` for questions carry kinds, option
ids and the fixed title. The question text, labels, free-text answer and
comment do not appear in event data. Activity still describes the event.

### AC-010 — A non-answer never reads as consent

The Eino protocol client returns an error for `declined` and `expired`, and
the bundled Developer stops instead of shipping. Expiry on timeout or
interrupt never approves, whatever the approval detail contains.

## Decisions

All decisions are open and need the maintainer.

| Decision | Proposal | Alternatives |
| --- | --- | --- |
| D-01 — callback grant (AC-007) | Require `human.ask` on the callback path, and add the grant to the bundled Eino Developer and example graphs in the same change. | Keep the per-turn token scope as the only check. |
| D-02 — limits and filtering (AC-002) | Move Chat's limits and credential filtering into the hitl decision so they apply on every path. | Keep them in Chat only and add size limits elsewhere. |
| D-03 — interrupted questions (AC-006) | Expire pending questions on interrupt, as for delegation. | Keep them pending and reattach the redelivered turn to the same question. |
| D-04 — callback result (AC-004) | Return the structured result with `200` for every outcome and retire `409 no_answer`, with a Runtime Protocol note. | Keep `409` for declined and expired questions. |
| D-05 — free "other" option | Not in this specification: a person who wants something else rejects with a comment. | An `allowOther` flag that adds a bounded free-text option. |

## Explicit exclusions

- Notifications through email, Slack, chat platforms or any other external
  connector.
- Several questions in one approval, forms, and conditional follow-up
  questions.
- Rich text, Markdown, images or links in questions and labels.
- Default answers, and answers chosen by a model without the person's
  confirmation.
- Tracker clarification questions (RUN-007), which use issue comments and
  remain separate.
- Changes to other approval kinds (tool, turn, message, delegation,
  environment).
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- **An older client sends `answer` for a choice question.** The server
  refuses it with `400`, naming `selected`.
- **A label contains instruction-like text.** It is shown as text with the
  asking node and execution. The agent receives its own stored label.
- **Two people answer at once.** The first decision wins and the second gets
  `409`, as today.
- **The turn times out while a question is pending.** The question expires
  with `system:cancel`, and the agent's turn fails as it does today.
- **The store fails while deciding.** The decision returns an error and the
  approval stays pending; no result reaches the agent.
- **Compatibility.**
  - Approving a question with an empty answer, which the CLI and API accept
    today, is refused.
  - External runtimes calling the ask callback without a `human.ask` grant
    start getting `403` (D-01).
  - External runtimes that read only `answer` must read `status` (D-04).
  - Event consumers that read the question from `approval.requested` get the
    fixed title instead.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md).
- On delivery, reconcile the tool permissions, Runtime Protocol, state
  machines and approvals guides, the OpenAPI document, the TASK-012 matrix
  row for deciding a `human.ask` request, `docs/state-machines.md`, which
  today says a rejected question returns an error, `docs/events.md` for the
  question event data, and the Activity event descriptions.

## History

- 2026-12-12: Drafted and revised after an
  independent review (non-answers, expiry path, empty selections, event
  data). D-01 to D-05 open.
