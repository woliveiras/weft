---
id: RUN-013
title: Automatic Merge Eligibility and Review Routing
summary: After task delivery opens a pull request, let weftd route it to human review or to automatic merge. Deterministic rules decide eligibility, a read-only reviewer agent can only ask for a person, and only weftd ever merges.
status: planned
scope: [per-repository automatic merge policy, deterministic eligibility evaluation, reviewer downgrade-only signal, merge consent scope, routing to human review, weftd-owned merge execution, merge rate limits, routing and merge audit, Software Factory reference update]
risk: high
risk_domains: [unreviewed code reaching a protected branch, prompt injection of the reviewing agent, self-approval by the factory, merge of a revision other than the one evaluated, weakened tests passing checks, credential and provider-rule bypass]
reversibility: Off by default and enabled per repository by an administrator. Disabling the policy returns every pull request to human review. A merge already performed is reverted only through the provider; Weft never reverts on its own.
change_surfaces: [server/internal/scm, server/internal/taskauth, server/internal/taskrun, server/internal/tools, server/internal/graph, server/internal/domain, server/internal/api, web/src, examples/graphs/software-factory.yaml, docs]
contracts: [repository merge policy document, eligibility rule set and reasons, merge consent scope, reviewer signal tool, delivery.merge_routed and scm.pull_request_merged events, task delivery states, graph validation errors for reviewer and merge grants]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation. Independent security review before any adapter is enabled.
navigation: [specs/README.md, specs/runtime-and-delivery/automatic-merge-eligibility/matrix.md]
documentation: Update docs/security.md, docs/tool-permissions.md, docs/task-authorization.md, docs/task-workflows.md and the SCM setup guides with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release, enabling merge on any real repository]
dependencies: [INT-009, RUN-005, TASK-006, TASK-010, ENV-004]
---

# Automatic Merge Eligibility and Review Routing

Every pull request that Weft opens waits for a person today. For small, well
tested changes, that wait is the slowest part of the factory. This
specification lets a pull request skip human review only when Weft can show,
without trusting any agent, that the change is small, verified and outside
sensitive areas, and when a separate reviewing agent has not objected.

The principle is asymmetric: rules decide who may skip a person, and an agent
can only send work back to a person. No agent ever holds the power to merge.

## Current behavior

- **Merge is unavailable.** `scm.pull_request.merge` is registered but always
  fails without contacting the provider
  (`server/internal/scm/review_merge.go:25-56`). A preflight followed by an
  expected-head mutation cannot close a retarget race: a concurrent retarget
  can keep the head while changing the destination. `AutomaticMerge` is false
  for GitHub, Bitbucket Cloud and Bitbucket Data Center
  (`server/internal/scm/kinds.go`). INT-009 AC-005 keeps merge unavailable for
  an adapter until its atomic head-and-destination guarantee is qualified.
- **Opening a pull request.** Task delivery requires passing required checks
  and, unless consent is Automatic, a recorded human candidate review; without
  one, delivery fails as stale. It then asks for the connection's pull
  request approval unless an administrator turned it off, and re-verifies the
  candidate after the wait
  (`server/internal/scm/repository_delivery.go:154-207`). It refuses to target
  the default branch for pushes. `scm.pull_request_opened` records head and
  base SHAs.
- **Checks.** `check.run` runs a declared check in the agent's sandbox under
  the agent's `shell.exec` grant. The gateway records `check.completed` with a
  fingerprint of the workspace head and state. Required checks are evaluated
  against the current head and state (`server/internal/tools/required_checks.go`).
  `CheckFilesChanged` flags modified test and check-definition files
  (`server/internal/tools/check_workspace.go:41-48`) but blocks nothing. The
  fingerprint does not cover files Git ignores, such as `node_modules` or
  caches, so a check run in the author's sandbox can pass on state the agent
  prepared.
- **Provider state.** `scm.pull_request.read` reports provider checks.
  Required branch rules are always reported as `unavailable`: Weft reads no
  branch protection (`server/internal/scm/review_evidence.go:166, 247, 283`,
  `server/internal/scm/review_read.go:151`).
- **Reviews.** `scm.pull_request.review` publishes `approved` or
  `changes_requested`, bound to head and base SHA, and states that it is not a
  provider approval or a merge. Any holder of the grant can publish, and
  anyone with access to the provider can post a comment that looks like one.
- **Merge tool and grants.** `scm.pull_request.merge` is not explicit-grant
  only; it refuses unless the grant name is exactly `scm.pull_request.merge`
  (`server/internal/scm/review_merge.go:39-40`).
- **Consent.** Manual, Assisted and Automatic task consent cover push and pull
  request creation. No mode covers merge
  (`server/internal/taskauth/policy.go`).
- **Software Factory example.** `examples/graphs/software-factory.yaml` holds
  no SCM tools. Its "release" appends to `RELEASES.md` behind a channel with
  `approval: true`.

## Threat model

- **The reviewing agent is a target.** It reads a diff written by another
  agent, which may have been steered by an issue, a fetched page or a
  repository file. The diff can address the reviewer directly. Its verdict is
  therefore allowed only to make the outcome stricter.
- **Correlated errors.** A reviewer on the same model as the author tends to
  miss the same things. The reviewer's approval is necessary, never
  sufficient.
- **Self-approval.** Without independent rules, the factory writes and
  approves its own code. Eligibility is computed by weftd from evidence the
  agents cannot write.
- **Weakened checks.** An agent that can write test files can make checks
  pass by weakening them, for example with a new Go `TestMain` that exits
  early, a new `conftest.py`, or edited snapshots and fixtures. Any change to
  tests, test setup, fixtures or check definitions removes eligibility.
- **Prepared sandboxes.** An agent can shadow binaries or plant ignored files
  in its own sandbox. Checks counted for eligibility run again in a clean
  sandbox that weftd builds from the delivered commit.
- **Revision races.** A pull request can gain commits or change destination
  between evaluation and merge. The merge binds the exact evaluated head and
  destination at the provider, or does not happen.
- **Provider rules.** Weft cannot read branch protection. It never asks for a
  bypass, so the provider's own rules still apply at merge.

## Behavior and invariants

### Repository merge policy

- An administrator enables automatic merge per SCM connection and repository
  with a versioned policy document. Without a policy, every pull request goes
  to human review, as today. A connection-wide or installation-wide switch can
  disable the feature regardless of repository policies.
- The policy holds:
  - the base branches that may receive automatic merges;
  - size limits: changed files and changed lines (D-01);
  - additional protected path patterns;
  - the required review: which workflow and node may act as reviewer;
  - the provider check names that must succeed;
  - rate limits: automatic merges per repository per day and per
    installation per day;
  - the merge method allowed by the repository (merge, squash or rebase).
- Saving a policy needs the admin role and is audited with its revision. Each
  routing decision records the policy revision it used.

### Merge consent

- Merge is a separate consent item, `delivery.merge`, chosen by a person
  when authorizing the task. TASK-006 consent today is a mode plus a reviewed
  scope; `delivery.merge` becomes part of that reviewed scope and of its
  fingerprint, so adding or removing it invalidates earlier consent. It is
  never implied by Automatic mode and never granted by a model. A task
  without it is routed to human review even when everything else passes.

### Deterministic eligibility

After task delivery opens or updates a pull request, weftd evaluates every
rule below from its own records and the provider. Each failed rule becomes a
reason in a closed set (D-03). A pull request is eligible only if every rule
passes.

| Rule | Passes when |
| --- | --- |
| `policy` | The repository has an enabled policy, and the base branch is in its list. |
| `consent` | The task holds the `delivery.merge` scope. |
| `candidate` | The pull request head is the candidate weftd delivered, and no commit was added outside the delivery. |
| `verified_checks` | weftd re-ran every required check in a fresh sandbox built from the delivered commit, with no state from the author's sandbox, and each passed. Results from the author's own `check.run` never count. |
| `provider_checks` | Every provider check named in the policy reported success for that head. A pending, failed, unknown or missing named check fails the rule, and so does an empty report. |
| `check_files` | No test file, test setup, fixture, snapshot, golden or `testdata` file, or check definition was added, modified, renamed or deleted (D-02). |
| `protected_paths` | No changed path matches the built-in protected list or the policy's additions. |
| `size` | Changed files and lines are within the policy limits. |
| `state` | The pull request is open, not a draft, mergeable as reported by the provider, and targets the evaluated base. |
| `rate` | The repository and installation daily limits are not reached. |
| `review` | weftd's own audit shows a `scm.pull_request.review` call with verdict `approved`, bound to this head and base, made by the policy's reviewer node inside the same task's execution tree, and that node did not request human review. Provider comments never count. |

- **Built-in protected paths.** Administrators can add patterns but cannot
  remove these (D-04):
  - CI and automation: `.github/**`, `.gitlab-ci.yml`, `.circleci/**`,
    `Jenkinsfile`, `.weft/**`, `CODEOWNERS`;
  - build and dependencies: `go.mod`, `go.sum`, `package.json`, lockfiles,
    `pyproject.toml`, `requirements*.txt`, `Cargo.toml`, `Cargo.lock`,
    `pom.xml`, `build.gradle*`, `Makefile`, `*.mk`;
  - deployment and infrastructure: `Dockerfile*`, `docker-compose*`,
    `deploy/**`, `*.tf`, Kubernetes manifests;
  - data and access: `**/migrations/**`, `**/auth/**`, `**/security/**`,
    `.env*`, and files matching secret-shaped names;
  - package and toolchain settings: `.npmrc`, `.yarnrc*`, `go.work`,
    `vendor/**`, `.gitattributes`, `.gitmodules`.
- **Matching rules.** Patterns match case-insensitively. A rename is checked
  against both its old and new path. Any symlink, file-mode change, submodule
  change or binary file makes the pull request ineligible with reason
  `protected_paths`.
- A rule that cannot be evaluated, for example because the provider is
  unreachable, fails with reason `unavailable`. Unknown never counts as
  passing.

### The reviewer can only downgrade

- The reviewer is a native-runtime node named in the policy by workflow and
  node. Graph validation allows it only these grants, so new tools are
  excluded by default:
  - reading: `filesystem.read`, `filesystem.list`, `filesystem.search`,
    `filesystem.stat`, `code.map`, `code.outline`, `git.read`, `git.status`,
    `git.diff`, `git.log`, `git.show`, `git.branches`;
  - review: `scm.pull_request.read`, `scm.pull_request.review`,
    `delivery.request_human_review`;
  - the native platform tools `emit`, `state_get`, `state_set`, `finish`.

  Any other grant on that node fails validation, with no override. This
  excludes every write, shell, HTTP, MCP, checkpoint, environment and
  delegation tool.
- The reviewer gets one new tool, `delivery.request_human_review`, with a
  reason of up to 600 bytes. Calling it routes the pull request to a person
  regardless of every other rule. Weft offers no tool that requests or forces
  a merge.
- A missing review, a `changes_requested` verdict or a review bound to another
  head fails the `review` rule.

### Routing

- **Not eligible.** weftd routes the pull request to human review:
  - the task's delivery shows "human review required" with every failed rule
    and the reviewer's reason, if any;
  - weftd publishes a pull request comment listing the reasons, through the
    existing review summary path;
  - a person reviews and merges in the provider, as today.
- **Eligible.** weftd schedules the merge after a hold window (D-05). During
  the window, Approvals and the task show "automatic merge scheduled" with the
  evaluated head and a **Require human review** action for operators. Using it
  routes to human review, and nothing else can cancel a routing to human
  review.
- **Re-evaluation.** Any new commit, base change, check result or review
  restarts evaluation from the beginning. A decision is never carried to a
  different head.

### Merge execution

- Only weftd merges, using the SCM connection's credentials inside its own
  process, with the evaluated head and destination enforced at the provider.
  The merge never asks for an administrator or rule bypass.
- Merge stays unavailable for an adapter until INT-009 AC-005 qualifies its
  atomic head-and-destination guarantee. Until then, an eligible pull request
  is routed to human review with reason `adapter_unavailable`, and the task
  shows that it would have been eligible (D-06).
- The `scm.pull_request.merge` agent tool is removed from the tool registry.
  Merging becomes an internal weftd operation with no tool name, so no grant,
  wildcard or not, can reach it, and existing `*` or `scm.*` grants keep
  saving.
- This supersedes the part of INT-009 AC-005 in which the review workflow
  requests the merge. INT-009 keeps ownership of each adapter's atomic
  head-and-destination guarantee. Changing INT-009's intent needs the
  maintainer's decision (D-07).
- An uncertain outcome, such as a timeout after the request, is reconciled by
  reading the pull request before any retry. A merge is reported only after
  the provider shows the pull request merged at the evaluated head.
- A merge the provider refuses, for example because of branch protection,
  routes the pull request to human review with reason `provider_refused`.

### Software Factory reference

- The Software Factory example gains a read-only Reviewer that publishes a
  bound review summary and may call `delivery.request_human_review`, and a
  delivery path that opens a pull request through the existing task delivery.
  The example ships with no merge policy, so it routes to human review until
  an administrator enables one.

### Audit and observability

- `delivery.merge_routed` records the task, repository, pull request, head,
  base, policy revision, outcome (`human_review` or `automatic_merge`) and
  the reason codes. It never records diff content or the reviewer's text.
- `scm.pull_request_merged` records head, base, merge commit, method and the
  routing event it follows.
- Metrics count routing outcomes and reasons, merges, refusals and
  reconciliations with closed label sets.

## Acceptance criteria

### AC-001 — Off by default, enabled per repository by an administrator

Without a policy, every delivered pull request is routed to human review. Only
an admin can save a policy; the save is audited with its revision. The
installation and connection switches override any repository policy.

### AC-002 — Merge needs its own human consent

A task without the `delivery.merge` scope is routed to human review with
reason `consent`, whatever its consent mode. The scope cannot be set by a
model, an agent or Chat without the person's confirmation.

### AC-003 — Every eligibility rule is enforced by weftd

For each rule in the table, a fixture that breaks only that rule is routed to
human review with that rule's reason. A fixture that passes every rule is
eligible. A rule that cannot be evaluated fails with `unavailable`.

### AC-004 — Tests and checks cannot be weakened into eligibility

Adding, modifying, renaming or deleting a test, test setup, fixture,
snapshot, golden, `testdata` or check-definition file makes the pull request
ineligible with reason `check_files`. Checks counted for eligibility run in a
fresh sandbox from the delivered commit; a pass in the author's sandbox alone
fails `verified_checks`.

### AC-005 — Built-in protected paths cannot be removed

A change touching any built-in protected path, in any letter case or through
either side of a rename, is ineligible with reason `protected_paths`, as is
any symlink, mode change, submodule change or binary file. A policy that
tries to remove a built-in pattern is rejected on save.

### AC-006 — The reviewer can only downgrade

A graph whose reviewer node holds any grant outside the allowlist, or runs an
external runtime, fails validation naming the grant. Only weftd's own audit
of the reviewer's `scm.pull_request.review` call counts as a review.
`delivery.request_human_review` always routes to human review. No registered
tool lets an agent request, schedule or perform a merge.

### AC-007 — Decisions bind one head and are re-evaluated

A new commit, base change, check result or review after evaluation discards
the decision and starts a new evaluation. A scheduled merge for an old head
never runs.

### AC-008 — Hold window and human override

An eligible pull request waits for the hold window, visible in Approvals and
the task. An operator's **Require human review** routes it to human review
before the merge starts.

### AC-009 — Only weftd merges, atomically, without bypass

The merge runs in weftd with the evaluated head and destination enforced by
the provider, and never requests a bypass. An adapter without a qualified
guarantee routes eligible pull requests to human review with
`adapter_unavailable`. A provider refusal routes with `provider_refused`. An
uncertain outcome is reconciled before any retry and reported only once the
provider confirms it.

### AC-010 — Rate limits

When a repository or the installation reaches its daily limit, further
eligible pull requests are routed to human review with reason `rate`.

### AC-011 — Audit and metrics

Every routing decision emits `delivery.merge_routed` with the policy revision
and reason codes. Every merge emits `scm.pull_request_merged`. Neither carries
diff content or reviewer text. Metrics count outcomes and reasons.

## Decisions

All decisions are open and need the maintainer.

| Decision | Proposal | Alternatives |
| --- | --- | --- |
| D-01 — size limits | Defaults of 20 changed files and 400 changed lines; the policy can lower them, not raise them above an installation maximum. | No defaults; the policy must set them. |
| D-02 — test files | Block any change to tests, test setup, fixtures, snapshots and check definitions. Pull requests that add tests go to human review. | Allow added test files outside a denylist of setup patterns. Rejected in review because a new test file can disable a whole package, for example a Go `TestMain`. |
| D-03 — reason codes | The closed set in the eligibility table plus `unavailable`, `adapter_unavailable`, `provider_refused` and `reviewer_request`. | Free-text reasons. |
| D-04 — protected paths | The built-in list above, extendable but not removable. | Fully administrator-defined list. |
| D-05 — hold window | 10 minutes by default, minimum 2 minutes, set in the policy. | No hold window. |
| D-06 — phasing | Deliver routing, reasons and the "would have been eligible" signal first. Enable merge per adapter only after INT-009 AC-005 qualifies it and an independent security review passes. | Wait for adapter qualification before delivering anything. |
| D-07 — INT-009 AC-005 | Record that RUN-013 supersedes the agent-requested merge in INT-009 AC-005, and leave the adapter guarantee with INT-009. | Keep an agent-requested merge path beside RUN-013. |

## Explicit exclusions

- Merging from Weft after a human review. People merge in the provider.
- Reading or configuring provider branch protection.
- Automatic revert after a merge.
- Merging pull requests that Weft did not deliver.
- Notifications through external connectors.
- Any agent-held merge grant, including for administrators' own graphs.
- Implementation, commit, deployment, release and enabling merge on any real
  repository in this review increment.

## Edge, failure, compatibility and recovery scenarios

- **A person pushes a commit to the branch during the hold window.** The
  `candidate` rule fails and the pull request goes to human review.
- **The diff contains text addressed to the reviewer.** The reviewer is
  read-only and can only downgrade; the rules decide eligibility.
- **A provider check is still running.** `provider_checks` fails, and
  evaluation repeats when the provider reports a result.
- **weftd restarts with a merge scheduled.** On recovery, scheduled merges are
  re-evaluated from the start; none runs from memory.
- **The merge request times out.** weftd reads the pull request. Merged at the
  evaluated head: reported once. Not merged: routed to human review with
  `unavailable`. It never sends a second merge blindly.
- **Multi-repository task (TASK-010).** Each repository's pull request is
  evaluated and routed on its own. One repository merging automatically never
  implies another.
- **Compatibility.** No behavior changes for repositories without a policy.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md).
- On delivery, reconcile INT-009 AC-005 and its matrix row for guarded merge,
  the security model and threat table, tool permissions, task authorization
  and the SCM setup guides.

## History

- 2026-12-12: Drafted with a security-first design,
  then revised after an independent review: checks re-run in a clean sandbox,
  any test change blocks eligibility, a reviewer allowlist, audit-bound review
  evidence, named provider checks, wider path rules and removal of the agent
  merge tool. D-01 to D-07 open.
