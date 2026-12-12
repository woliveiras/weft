# TASK-014 behavior and oracle matrix

Provenance labels:

- `spec-derived`: proposed intent recorded before implementation, pending
  maintainer review.
- `implementation-aware`: a regression expectation from current behavior of
  `human.ask`, hitl approvals, the approvals API and the ask callback.

Rows tied to a decision cite it; D-01 to D-05 are open. All verification is
planned; no acceptance evidence has been collected for TASK-014 yet.

| Criterion | Scenario | Invariant | Observable oracle | Oracle provenance | Planned verification | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| [AC-001](./spec.md#ac-001--question-kinds-and-options-are-validated-at-ask-time) | `human.ask` with each kind and valid options | Kinds accepted | An approval of kind `question` is created with the kind, options and bounds in its detail. | spec-derived (AC-001) | Tool unit tests | Pending |
| AC-001 | `human.ask` with only `question` | Compatible default | The detail is read as `text` and the person answers in free text. | spec-derived (AC-001); implementation-aware (current schema) | Tool unit test | Pending |
| AC-001 | `multiple_choice` with `minSelections: 0` | No empty approve | Tool error naming `minSelections`. | spec-derived (AC-001) | Tool unit test | Pending |
| AC-001 | One option; 11 options; duplicate id; duplicate label; id `Bad Id`; label over 200 bytes; options on `text`; renamed `yes_no` options; `minSelections > maxSelections`; question over 2,000 bytes | Ask-time validation | A tool error names the field, and no approval exists afterwards. | spec-derived (AC-001) | Table-driven unit test; store check | Pending |
| [AC-002](./spec.md#ac-002--every-answering-path-is-validated-on-the-server) | Approve `single_choice` with no id, two ids or an unknown id; `multiple_choice` below the minimum, above the maximum or with a repeated id | Server-side validation | `400` naming `selected`; the approval stays pending. | spec-derived (AC-002) | hitl unit tests; API integration | Pending |
| AC-002 | Approve a `text` question with an empty answer, via API and via `weft approve` | No silent approval | `400`; the approval stays pending. | spec-derived (AC-002); implementation-aware (API accepts it today) | API and CLI integration | Pending |
| AC-002 | Reject with a selection or a text answer | Reject carries no answer | `400`. | spec-derived (AC-002); implementation-aware (Chat rule) | API integration | Pending |
| AC-002 | Oversized answer and comment, a control character, a credential-shaped string, from API, CLI and Chat | Same limits everywhere | Each path refuses with the same reason. | spec-derived (AC-002, D-02) | Integration across the three paths | Pending |
| AC-002 | Two concurrent valid decisions | First decision wins | One settles; the other gets `409`. | implementation-aware (hitl conditional update) | hitl integration | Pending |
| [AC-003](./spec.md#ac-003--structured-storage-with-a-compatible-plain-text-answer) | Decide a choice question, then read the approval | Structured storage | `response.selected` holds the ids; `answer` holds the labels joined by `, `. | spec-derived (AC-003) | Store round-trip on SQLite, PostgreSQL and filesystem | Pending |
| AC-003 | A pending approval stored before the change, with detail `{question}` only | Old records keep working | Listed, shown and answered as `text`. | spec-derived (AC-003) | Store fixture test | Pending |
| [AC-004](./spec.md#ac-004--same-result-on-both-runtime-paths) | The same answered, declined and expired question through the gateway tool and through the ask callback | Path parity | Both return the same result body; selected ids come with their stored labels; the comment is separate. | spec-derived (AC-004, D-04) | Engine integration with a native agent and an external test runtime | Pending |
| [AC-005](./spec.md#ac-005--no-question-answers-itself) | A question with a short `timeout` and nobody answering | No self-answer | The result is `expired` with no selection. | spec-derived (AC-005) | hitl integration with a fake clock | Pending |
| AC-005 | `timeout` above `turnTimeout`; `onTimeout: approve` in the call | Bounded expiry | Tool error naming the field. | spec-derived (AC-005) | Tool unit test | Pending |
| AC-005 | Chat proposes a selection and the person never confirms | Confirmation required | The approval stays pending until the review expires. | spec-derived (AC-005); implementation-aware (Chat reviewed decisions) | Chat integration | Pending |
| [AC-006](./spec.md#ac-006--interrupted-executions-expire-their-questions) | Restart `weftd` while a question is pending, then answer it | Interrupt expiry | The question is `expired` with `system:interrupt`; the answer gets `409`; the redelivered turn creates a new question. | spec-derived (AC-006, D-03); implementation-aware (delegation expiry on interrupt) | Engine recovery integration | Pending |
| [AC-007](./spec.md#ac-007--callback-questions-require-the-grant) | External replica without `human.ask` calls the ask callback | Callback grant | `403` and a `tool.denied` event. | spec-derived (AC-007, D-01) | API integration | Pending |
| AC-007 | Bundled Eino Developer in the example graph asks its rework question | Shipped graphs keep working | The question is created and answered. | spec-derived (AC-007) | Eino integration test | Pending |
| [AC-008](./spec.md#ac-008--console-chat-and-cli-answer-every-kind) | Console card for each kind | Right control and gating | Radio or checkbox controls; **Answer** disabled until the selection is valid; decided card shows labels and comment. | spec-derived (AC-008) | Vitest component tests; Playwright smoke | Pending |
| AC-008 | Question and label containing `<img src=x>` and Markdown | Plain text rendering | The text appears literally; no element or link is created. | spec-derived (AC-008) | Vitest component test | Pending |
| AC-008 | `weft approvals show <id>` (new subcommand) and `weft approve <id> --select a --select b` | CLI parity | Options and ids are printed; the selection settles the approval. | spec-derived (AC-008) | CLI integration | Pending |
| [AC-009](./spec.md#ac-009--events-carry-ids-not-text) | Ask and answer questions of each kind with marker text in the question, labels, answer and comment | Events carry ids only | No marker appears in `approval.requested` or `approval.decided` data; kinds, ids and the fixed title do; Activity shows the fixed title. | spec-derived (AC-009); implementation-aware (events publish the whole approval today) | Event log integration; Vitest for event descriptions | Pending |
| AC-009 | A `message` approval with an edited payload over 1,200 bytes | Limits scoped to questions | The edited payload is accepted as today. | spec-derived (AC-002, D-02); implementation-aware (message approvals use `answer`) | hitl integration | Pending |
| [AC-010](./spec.md#ac-010--a-non-answer-never-reads-as-consent) | Bundled Developer's escalation question is declined, then expires | Non-answer is not consent | The Eino client returns an error each time and the Developer does not ship. | spec-derived (AC-010); implementation-aware (empty answer treated as ship today) | Eino integration test | Pending |
| AC-010 | A question approval whose stored detail was tampered to include `onTimeout: approve`, then expires and is interrupted | Expiry never approves | Status is `expired` both times; the agent receives `expired`. | spec-derived (AC-010) | hitl and engine integration | Pending |
