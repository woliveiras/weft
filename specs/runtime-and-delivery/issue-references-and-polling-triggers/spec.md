---
id: RUN-006
title: "Issue References and Polling Triggers"
summary: "Read reviewed issue references and start eligible labeled work through consent-bound polling."
status: implemented
scope: ["issue references and polling triggers"]
navigation: ["specs/README.md","specs/runtime-and-delivery/issue-references-and-polling-triggers/matrix.md"]
documentation: ["docs/task-workflows.md","docs/atlassian-bitbucket-setup.md","docs/tool-permissions.md"]
dependencies: ["TASK-006","TASK-007","INT-005","RUN-005"]
authority:
  granted: [specification, implementation, fixture verification, local commits]
  withheld: [live tracker writes, push, deployment, production qualification]
---

# Issue References and Polling Triggers

Read reviewed issue references and start eligible labeled work through consent-bound polling.

## Behavior and invariants

- Issue content reaches the task as data through the exact configured entry-agent tool grant. Saving or reviewing the reference performs no fetch.

- New polling work uses the RUN-007 readiness policy before claim by default.
- Each relabel operation changes only the selection or lifecycle labels it
  owns. Use specific reviewed gateway operations to preserve unrelated
  labels, including concurrent additions.
- The 2026-11-12 maintainer decision supersedes the previous selection
  default, lifecycle labels and Jira transitions across all trackers.
  Prior trigger formats and labels have no prototype compatibility contract.

## Acceptance criteria

### AC-001 — Reviewed issue reference

Issue content reaches the task as data through the exact configured entry-agent tool grant. Saving or reviewing the reference performs no fetch.

### AC-002 — Versioned polling and eligibility

Polling leases admit one eligible item per trigger, deduplicated by source, issue and workflow. Stale consent blocks execution; missed slots are coalesced. Preview and skipped reasons stay visible. The selection label defaults to
`weft:todo` and can be configured per trigger.
Create, edit and resume validate the authorization mode against the workflow's
effective isolation and grants using TASK-006. Incompatible modes produce an
`authorizationMode` field error. If stored consent is incompatible, the
runner pauses the trigger with the same reason before polling the tracker,
claiming an issue or creating a task draft.
An edit referencing a removed workflow, entry agent or explicitly selected
result agent returns HTTP 422 with the corresponding field error and preserves
the saved trigger and consent.
Automated GitHub polling shares a rolling budget of
[30 search calls per minute](https://docs.github.com/en/rest/rate-limit/rate-limit)
across the installation with the operator's matching-issues preview.
Agent searches through MCP use their connection quota and are outside the
trigger budget. Preview reserves search capacity while leaving trigger and
tracker state read-only. Each trigger poll spends at most eight
search calls verifying held scope and may spend one more on admission.
The runner checks the least recently verified holds first and surfaces
budget deferrals in trigger state and Activity. Across due GitHub triggers,
polling gives deferred triggers the first turn and orders each group by
least recent shared-budget grant. A trigger deferred by the shared
budget is due again when the oldest charged search leaves the rolling
window, independently of its configured polling interval.

### AC-003 — Gateway write-back

Claim and completion use reviewed tracker tools and report task or PR links.
Claim replaces the selection or hold label with `weft:wip`. Failed start,
failed work, cancellation or missing required delivery uses
`weft:needs-attention` with a failure comment explaining the next action
and pauses the trigger for review. Readiness uses the same label with a
comment distinguishing a question from a failure. Successful Weft delivery
with an open PR replaces `weft:wip` with `weft:done` while human review is
pending.

### AC-004 — Issue closure on merge

For a GitHub issue, the PR created by Weft includes the GitHub closing
reference in its body so that the merge closes the issue. Use `Closes #N`
when the PR and issue share a repository, and `Closes owner/repo#N` when
they differ. Derive the repository and issue number from the admitted
tracker identity. Auto-closing Jira
issues and other non-GitHub trackers on PR merge is excluded.

## Explicit exclusions

- Jira status transitions at any stage of the trigger lifecycle are excluded.
- Authenticated Jira/GitHub webhooks are deferred. Live real-account qualification is PROD-14.
  The constraints any future webhook intake must meet are recorded in
  [Deferred: authenticated webhook intake](#deferred-authenticated-webhook-intake).

These describe the implemented lifecycle. Planned optional Jira workflow
mappings and cross-provider closure handling are owned by
[INT-009 AC-001/003/004](../../providers-and-integrations/portable-issue-and-source-control/spec.md).
They are not enabled by documenting the extension; current comments/labels and
the exclusion above remain effective until explicit adoption.

## Deferred: authenticated webhook intake

Webhook intake remains deferred. It adds no acceptance criterion to RUN-006
and enables nothing today. This section records the design constraints that
a future intake must meet, so the specification that adopts it starts from
them. That specification owns its acceptance criteria and matrix.

### Why it is wanted

Polling waits up to one interval, spends the shared tracker budget even when
nothing changed, and can only start work from trackers Weft knows how to
query. A verified delivery from the provider removes the wait and the idle
polls. Giving a provider a Weft API token to call message injection is not
an acceptable substitute: that token can do far more than wake a trigger.

### Design constraints

- **A delivery wakes a trigger; it does not admit work.** A verified
  delivery only makes its trigger due for an immediate poll. Eligibility,
  RUN-007 readiness, stored consent, the shared search budget, leases and
  deduplication by source, issue and workflow apply exactly as for a
  scheduled poll. The scheduled poll keeps running as reconciliation, so a
  lost or rejected delivery delays work by at most one interval and never
  loses it.
- **One endpoint and one secret per trigger.** The endpoint path carries a
  long random identifier, not one derived from the trigger name or ID. It
  accepts no call until a secret is configured. It never accepts a Weft API
  token. The secret is stored encrypted like other credentials and shown at
  most once. Rotating the secret or the endpoint invalidates the old one
  immediately. Removing intake deletes both.
- **Provider signatures over the raw body.** The signature is checked over
  the exact bytes received, before parsing, with a constant-time comparison.
  Each provider scheme is implemented and qualified separately (PROD-14).
  A scheme with a timestamp rejects deliveries outside a short tolerance
  window. A shared-secret bearer header is acceptable only for callers that
  have no signature scheme (D-02).
- **Replays and repeats are bounded.** Deliveries are deduplicated by the
  provider's delivery identifier for a retention window, because providers
  resend. Because a delivery only wakes a trigger, a replay that passes the
  checks can at most cause one extra poll.
- **Limits and flood handling.** Bodies over a size limit and calls over a
  per-endpoint rate are rejected. A sustained flood of rejected calls pauses
  the endpoint, records why, informs operators in trigger state and Activity,
  and stays paused until an operator resumes it.
- **The payload is untrusted and minimal.** Weft extracts only what it needs
  to locate the trigger and, at most, the affected issue identifier. The
  payload is never passed to an agent. Issue content still reaches the task
  only through the exact entry-agent tool grant (AC-001).
- **Observable without leaking.** Accepted, rejected, duplicate and paused
  outcomes produce events and bounded-label metrics with the reason, never
  the body, the signature or the secret. Trigger state shows recent
  deliveries with time, outcome and reason.
- **Exposure is explicit.** The endpoint exists only when the installation
  configures a public HTTPS base URL for it. Without one, no route is served
  and polling continues unchanged.

### Open decisions for the adopting specification

- **D-01 Providers.** Which provider schemes come first (GitHub, Bitbucket
  Cloud, Bitbucket Data Center, Jira Cloud), and whether a provider without
  a signature scheme is supported at all.
- **D-02 Generic callers.** Whether a bearer secret or the Standard Webhooks
  scheme is offered for scripts and automation services, and for which
  trigger kinds.
- **D-03 Listener.** Whether the endpoint is served on the public listener
  or on a dedicated listener that can be exposed alone.
- **D-04 Reachability.** How an installation without a public address (for
  example a laptop) receives deliveries: a documented tunnel the operator
  runs, or no webhook support for that installation.
- **D-05 Scope.** Whether intake stays limited to issue triggers, or a
  separate capability later lets a delivery start event workflows with a
  payload, which would need its own untrusted-input and consent design.

## Open decisions

- The local-first fixtures cover claim and completion. The documented live issue-to-PR scenario needs authorized external resources.

## History

- 2026-12-10. The maintainer recorded design constraints and open decisions
  for the deferred authenticated webhook intake. Intake remains deferred and
  no acceptance criterion changed.

- 2026-11-17. Maintainer decision OPS-003: reviewed console creation and scope edits record admin consent; declarative creation/updates require an explicit record-consent flag, otherwise save paused with `consent required`. This replaces edit-then-resume consent for console scope edits, while preserving mode validation and runner preflight.

- 2026-11-12. The maintainer approved the RUN-007 readiness policy and the
  `weft:todo`, `weft:wip`, `weft:needs-attention` and `weft:done` cycle.

- 2026-10-19. FLOW-04 added explicitly reviewed issue references.
- 2026-10-30. Phase C selected polling with existing scheduled loops and leases. TRIG-01–07 were recorded complete with fixtures by 2026-11-11.

## Reconciliation

- [task-workflows.md](../../../docs/task-workflows.md), [atlassian-bitbucket-setup.md](../../../docs/atlassian-bitbucket-setup.md), [tool-permissions.md](../../../docs/tool-permissions.md).
- [Behavior and oracle matrix](./matrix.md).
- [Historical evidence](./evidence.md).
