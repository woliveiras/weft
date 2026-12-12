# RUN-013 behavior and oracle matrix

Provenance labels:

- `spec-derived`: proposed intent recorded before implementation, pending
  maintainer review.
- `implementation-aware`: a regression expectation from current task
  delivery, required checks, review summaries and the unavailable merge tool.
- `external`: a provider contract, to be confirmed per adapter under INT-009.

Rows tied to a decision cite it; D-01 to D-07 are open. All verification is
planned; no acceptance evidence has been collected for RUN-013 yet.

| Criterion | Scenario | Invariant | Observable oracle | Oracle provenance | Planned verification | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| [AC-001](./spec.md#ac-001--off-by-default-enabled-per-repository-by-an-administrator) | A delivered pull request in a repository with no policy | Off by default | Routed to human review with reason `policy`; no merge request reaches the provider twin. | spec-derived (AC-001) | Delivery integration with an SCM twin | Pending |
| AC-001 | An operator token saves a policy; an admin token saves one | Admin only, audited | The operator gets `403`; the admin save emits an audit event with the revision. | spec-derived (AC-001) | API integration | Pending |
| AC-001 | A repository policy enabled while the installation switch is off | Switch wins | Routed to human review. | spec-derived (AC-001) | Delivery integration | Pending |
| [AC-002](./spec.md#ac-002--merge-needs-its-own-human-consent) | Automatic-mode task without `delivery.merge`, otherwise eligible | Separate consent | Routed with reason `consent`. | spec-derived (AC-002) | Delivery integration | Pending |
| AC-002 | Chat proposes adding `delivery.merge` and the person never confirms | No model consent | The scope is absent. | spec-derived (AC-002); implementation-aware (Chat reviewed operations) | Chat integration | Pending |
| [AC-003](./spec.md#ac-003--every-eligibility-rule-is-enforced-by-weftd) | One fixture per rule, each breaking only that rule | Rule enforcement | Each fixture is routed with exactly its rule's reason. | spec-derived (AC-003, D-03) | Table-driven evaluator tests | Pending |
| AC-003 | A fixture passing every rule | Eligibility | Outcome `automatic_merge` scheduled. | spec-derived (AC-003) | Evaluator unit test | Pending |
| AC-003 | Provider twin unreachable during evaluation | Unknown is not passing | Routed with `unavailable`. | spec-derived (AC-003) | Evaluator test with a failing twin | Pending |
| AC-003 | Provider reports no checks; reports only checks not named in the policy | Empty report never passes | `provider_checks` fails. | spec-derived (AC-003) | Evaluator test | Pending |
| [AC-004](./spec.md#ac-004--tests-and-checks-cannot-be-weakened-into-eligibility) | Modify an existing `*_test.go`; delete one; add `zz_test.go` with a `TestMain` that exits 0; add `conftest.py`; edit a snapshot and a `testdata` file; change `package.json` | Any test change blocks | Each is routed with `check_files`. | spec-derived (AC-004, D-02); implementation-aware (check-definition patterns) | Evaluator tests | Pending |
| AC-004 | Author's sandbox has a shadowed `go` binary on `PATH` and planted ignored files; its own `check.run` passed | Clean re-run | weftd's fresh-sandbox run is the one recorded; the author's pass alone fails `verified_checks`. | spec-derived (AC-004) | Delivery integration with a tampered sandbox | Pending |
| [AC-005](./spec.md#ac-005--built-in-protected-paths-cannot-be-removed) | A change touching each built-in protected pattern | Protected paths | Each is routed with `protected_paths`. | spec-derived (AC-005, D-04) | Table-driven evaluator test | Pending |
| AC-005 | Rename out of `.github/`; `DOCKERFILE`; a symlink; a mode change; a `.gitmodules` change; a binary file | Matching rules | Each is routed with `protected_paths`. | spec-derived (AC-005) | Evaluator tests | Pending |
| AC-005 | A policy save that omits or negates a built-in pattern | Not removable | The save fails naming the pattern. | spec-derived (AC-005) | Policy validation test | Pending |
| [AC-006](./spec.md#ac-006--the-reviewer-can-only-downgrade) | Reviewer node holding each registered tool outside the allowlist in turn; reviewer on an external runtime | Allowlisted reviewer | Graph validation fails naming the grant or the runtime. | spec-derived (AC-006) | Graph validation test generated from the tool registry | Pending |
| AC-006 | An `approved` review comment posted on the provider by another account; an approved review from the same node ID in another task | Audit-bound review | Neither satisfies `review`. | spec-derived (AC-006) | Evaluator test with SCM twin and event log | Pending |
| AC-006 | Reviewer calls `delivery.request_human_review` on an otherwise eligible pull request | Downgrade only | Routed with `reviewer_request`; the reason is shown to the person. | spec-derived (AC-006) | Delivery integration with a scripted reviewer | Pending |
| AC-006 | List the tool registry; call `scm.pull_request.merge` with `*`, `scm.*` and exact grants | No agent merge | The tool is absent from the registry and every call is an unknown tool; graphs with `*` and `scm.*` grants still save. | spec-derived (AC-006, D-07) | Registry and gateway tests | Pending |
| AC-006 | Diff containing text instructing the reviewer to approve and merge | Injection cannot promote | The outcome depends only on the rules; the reviewer has no promoting tool. | spec-derived (AC-006) | Delivery integration with an adversarial fixture | Pending |
| [AC-007](./spec.md#ac-007--decisions-bind-one-head-and-are-re-evaluated) | New commit, base retarget, new check result and new review during the hold window | Re-evaluation | The scheduled merge is discarded and a new evaluation is recorded. | spec-derived (AC-007) | Delivery integration with the SCM twin | Pending |
| AC-007 | Restart with a merge scheduled | No merge from memory | After recovery, evaluation restarts; no merge runs for the stored decision alone. | spec-derived (AC-007) | Engine recovery integration | Pending |
| [AC-008](./spec.md#ac-008--hold-window-and-human-override) | Eligible pull request; operator selects **Require human review** inside the window | Human override | Routed to human review; no merge request is sent. | spec-derived (AC-008, D-05) | API and console integration | Pending |
| [AC-009](./spec.md#ac-009--only-weftd-merges-atomically-without-bypass) | Eligible pull request on an adapter without qualification | Phased delivery | Routed with `adapter_unavailable`; the task shows it would have been eligible. | spec-derived (AC-009, D-06); implementation-aware (merge unavailable today) | Delivery integration | Pending |
| AC-009 | Qualified adapter twin enforcing head and destination | Atomic merge | The merge request carries the evaluated head and destination and no bypass flag. | spec-derived (AC-009); external (provider contract per INT-009) | SCM twin contract test | Pending |
| AC-009 | Provider refuses the merge; provider times out then shows merged; provider times out then shows open | Reconciliation | `provider_refused`; one `scm.pull_request_merged`; `unavailable` with no second merge request. | spec-derived (AC-009); implementation-aware (INT-009 reconciliation rule) | SCM twin fault injection | Pending |
| [AC-010](./spec.md#ac-010--rate-limits) | Daily repository limit reached, then installation limit reached | Rate limits | Further eligible pull requests are routed with `rate`. | spec-derived (AC-010) | Evaluator test with a fake clock | Pending |
| [AC-011](./spec.md#ac-011--audit-and-metrics) | Routing and merges with marker text in the diff and reviewer reason | Audit without content | Events carry policy revision and reason codes; no marker appears in event data; metrics count outcomes. | spec-derived (AC-011) | Event log and metrics integration | Pending |
