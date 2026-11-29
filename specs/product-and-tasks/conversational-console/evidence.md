# Conversational Console delivery evidence

## 2026-11-26 — Explicit Chat model selection

S23 exercises the configuration part of AC-003.

- `./scripts/go.sh test ./internal/api -run 'TestChatModelSettingsAPI|TestValidateChatModel' -count=1` passed. The test crossed authenticated HTTP, the actual model registry and SQLite. It verified the revision-zero initial selection, viewer denial, rejection of extra inference parameters, stale-write rejection, independent workflow default and preservation of a now-unavailable selection. The integration first reproduced a missing route before implementation.
- Web TypeScript checking and the focused Vitest suites for ChatModelSection, modelsNavigation and InstallationPages passed in the Node 22 fixture. The eight tests include preservation of the draft after a stale write.
- Playwright passed `chat-model.spec.ts` in Chromium against a disposable Go/SQLite installation. The administrator saved a model in the browser. A new viewer browser context read the same selection.
- `make lint`, `make build`, OpenAPI parse and role lookup, and `git diff --check` passed.

This slice checks explicit selection and registry availability. No inference
or external provider qualification was exercised. Conversation interpretation,
ownership, monitoring and session presentation require their own evidence.

## 2026-11-26 — Conversational task tracking

- Targeted Go tests for Chat interpretation, session persistence and API
  ownership passed in the repository's Docker Go toolchain. SQLite reopened
  the same store, loaded an archived watch and recorded one failed result from
  the task manager despite two reconciliation passes. The filesystem store
  admitted one session under concurrent retries. HTTP integration covered
  distinct owners, forbidden cross-owner operations, archive and shared mode.
- TypeScript checking and 35 focused Vitest checks passed. These include the
  default route and invalid-route recovery, manual navigation, onboarding
  removal, model handoff, accessible session status and disclosure.
- Chromium on three independent fixture installations passed both
  `chat-session.spec.ts` journeys. The task-tracking journey used the real
  browser, API, SQLite, task engine and watch worker with a scripted model
  provider. The browser switched sessions and closed before approval. The
  server recorded an unread terminal result before the session was reopened.
  The two-tab test reproduced stale history before the identity fix and
  verified that page state clears on a token change.
- Chromium passed 15 existing navigation, OAuth, onboarding and layout
  regressions. `make lint`, `make build`, the OpenAPI parse and
  `git diff --check` passed.

This slice verifies the task-monitoring portion of S11.

A later full Chromium comparison recorded 162 passed, 18 failed and 7 skipped
on the session commit (1542352). Its pre-implementation baseline (140bb61)
recorded 159 passed, the same 18 failures and 7 skipped. This comparison
found no additional failures. The broad browser suite remains failing.

## 2026-11-26 — Reviewed catalog agent creation

- Targeted Go unit and HTTP/SQLite integration passed. The checks covered the
  exact digest, expiry, role denial, explicit Portuguese confirmation, multiple
  pending-review ambiguity, refusal by button, replay, revision changes and a
  durable catalog receipt. The fixture also verifies that an unpriced call is
  admitted according to the existing policy when no monetary budget applies,
  and deferred when an applicable budget refuses unpriced calls.
- The TypeScript check and 24 focused Vitest checks passed. The reviewed card
  displays the instructions and read-only effect and submits a scoped decline.
- Chromium passed the full S11 fixture journey. An authenticated task watch
  continued while the user opened another session, reviewed and created a
  reusable agent, closed the browser and returned to the original result.
  The API observed exactly one created version with empty tool grants.
- `make test` passed, including 830 web tests, alongside `make lint`,
  `make build`, the OpenAPI parse and `git diff --check`. Live-provider
  environment overrides were excluded from the fixture run.

## 2026-11-26 — Indexed session lists and watches

- Targeted Go tests crossed SQLite and the filesystem store. Retained records
  had identical content and revisions after backfill, and the cursor kept its
  boundary after that session was archived. Reopened archived watches reported
  one unread result in Recents and cleared the count after a read marker.
- The same index test and storage conformance passed against an isolated
  PostgreSQL 17 instance. PostgreSQL qualification used a disposable fixture.
- Browser fixture replay passed, including an archived watch that kept running
  and produced one unread result. Restoring opened the same conversation in
  Recents. TypeScript and 21 focused web tests passed, including the Archived
  selector count and paging.
- `make lint`, `make build`, the OpenAPI parse and `git diff --check` passed.

## 2026-11-26 — Manual inspection from a conversation

A bounded destination selector now opens a known console page from the reply.
Unit tests rejected arbitrary routes and mixed action/navigation payloads.
HTTP and SQLite integration preserved the appropriate destination separately
for the viewer and administrator. Chromium followed the link to Budgets and
returned by browser Back to the same message with focus restored. TypeScript
and seven component tests passed.

## 2026-11-26 — S17 manual PR analysis

An authenticated HTTP/SQLite fixture verified that a viewer could not trigger an SCM read. A new PR head invalidated confirmation. A fresh proposal dispatched the pinned diff to one native workflow execution, and the chat returned its draft and execution ID. Repeated confirmation generated no additional analysis. The synthetic SCM received only GET requests. Native runtime tests rejected tool calls in review responses. External targets are outside this validation by maintainer decision.

## 2026-11-26 — Installation inspection from Chat

Authenticated HTTP and SQLite covered the 21 read-only resource types as a viewer with no selected Chat model. A scripted natural-language query returned the same saved workflow revision as the explicit read. Unit tests covered length limits, filtering sensitive values, malformed commands and forbidden mixed intents. Chromium navigated from the returned inventory to Workflows and back to the originating link.

## 2026-11-26 — Workflow-local instructions

For S14, HTTP and SQLite checks retained the catalog pin and prior graph version. An intervening edit invalidated confirmation. Two confirmations produced a single new revision. Chromium reviewed both instruction texts, saved the change and returned from the selected node to the originating chat.

## 2026-11-26 — One-time guidance to a running node

S14 now has fixture evidence for reviewed, run-scoped messages. A viewer could not prepare a send. Changing the run invalidated confirmation. Postgres 17, SQLite and filesystem conformance verified single pickup and exclusion of other runs and replicas. Chromium followed a live fixture from review through actual pickup and checked the durable node-chat receipt. The shared event carries message and run identifiers.

## 2026-11-26 — Installation configuration review

An HTTP and SQLite fixture exercised S18 with a three-object plan. Fault injection after the first write preserved the applied, failed and untouched outcomes. Replaying confirmation left the previous results in place. A manual edit invalidated the next review, and a fresh review then applied successfully. Chromium kept the task budget unchanged until confirmation and displayed the object receipt. No provider, external account or persistent installation was used.

## 2026-11-26 — Independent title retry

S26 passed targeted Go unit and HTTP/SQLite integration. A title-only model
call used the first request, preserved the approved review and recency, and
left the catalog unchanged. A repeat returned the recorded title without a
second model call. Filtered or malformed model output could not introduce an
operation. TypeScript, five focused component tests and OpenAPI parsing passed.

## 2026-11-26 — Reviewed workflow creation

S27 passed the Go unit and authenticated HTTP/SQLite integration checks. The
review preserved the explicitly selected catalog version after another version
was published. Repeated confirmation returned the same stopped workflow and
left the manual editor's intervening save intact in the collision scenario.
Chromium followed the review through the real API and store, opened the saved
canvas, and returned to the original conversation. TypeScript, nine focused
component tests, OpenAPI parsing, `make lint` and `git diff --check` passed.

## 2026-11-26 — Reviewed task drafts

S28 passed targeted Go unit and HTTP/SQLite integration checks. The operator
confirmed one task draft, replay returned its original ID, and the workflow
revision and input remained pinned. The test tried a concurrent editor save,
a viewer decision and a different owner's token. None admitted a task. The
Chromium journey saved a workflow, returned from its canvas, reviewed a task
on that version, and opened the saved draft in Tasks. The full Go suites for
`chat`, `taskconfig` and `api` passed. TypeScript, ten focused component
checks, OpenAPI parsing, `make lint`, `make build` and `git diff --check` passed.

## 2026-11-26 — Reviewed local task start

S29 passed the Go suites for `chat`, `taskauth`, `taskrun` and `api`. The
HTTP/SQLite journey admitted the approved revision once, retained the human
gate and appended the observed execution result on approval. A changed
authorization revision left the second task unstarted. Reopening SQLite
preserved an archived admission claim in the detached observation queue.
Chromium replayed the task start through the independent approval and
execution evidence. TypeScript, eleven focused component checks and OpenAPI
parsing passed.

## 2026-11-26 — Reviewed workflow runtime controls

S30 passed targeted Go unit and HTTP/SQLite checks. A reviewed workflow
started one run; pausing one node left the workflow and sibling active. A
manual graph save invalidated the old resume proposal. A fresh proposal
resumed the node, and the graceful stop settled through the native engine.
Chromium opened the reviewed runtime controls as an operator, verified the
observed state, inspected the exact node and returned to the conversation.
TypeScript, ten focused component checks and OpenAPI parsing passed.

## 2026-11-26 — Reviewed task retry

S32 passed targeted Go tests for the review, API and native retry. HTTP and
SQLite preserved one linked draft on repeat, fenced a changed source
revision, and left the original consent separate. Chromium rejected a
fixture task's held input, prepared a retry only after confirmation and
opened the linked draft in Tasks. TypeScript, eleven component checks,
OpenAPI parsing and `git diff --check` passed.

## 2026-11-26 — Shared catalog publication

S33 passed targeted Go unit and HTTP/SQLite tests. Repeating the review
returned the same immutable catalog version. The original version, saved
workflow pin and local override remained intact. A publication through the
manual API invalidated a pending review. Chromium verified the before and
after text, published version 2, inspected the preserved workflow pin through
the API and returned from Agents. TypeScript, twelve focused component
checks, OpenAPI parsing and `git diff --check` passed.

## 2026-11-26 — Catalog adoption on a workflow node

S34 passed targeted Go unit and real HTTP/SQLite tests. A node adopted the
requested version after a further publication. The sibling pin, parameters
and local override stayed intact. The save recorded its operation and fenced
another workflow identity. Versions with other shared changes went to the
manual editor. Chromium published a version, then adopted it after a separate
review and returned from the selected node. TypeScript, twelve focused
component checks, OpenAPI parsing and `git diff --check` passed.

## 2026-11-26 — Reviewed pending approvals

S35 passed focused Go unit, HTTP/SQLite and storage conformance checks on
SQLite, filesystem and a disposable PostgreSQL 17 instance. The earlier native deadline bounded confirmation.
The exact answer was recorded once, and a decision made in Approvals left
an old Chat confirmation without effect. Chromium approved held task input
as an operator, verified the native receipt and observed task success
through its separate link. TypeScript, eleven component checks, OpenAPI
parsing, `make lint`, `make build` and `git diff --check` passed.

## 2026-11-26 — Reviewed task cancellation

S36 passed targeted Go unit and authenticated HTTP/SQLite integration.
The cancellation closed the selected task's held input, retained its
history and left the other run and its approval active. A durable request
saved before engine delivery settled through background reconciliation.
Repeated confirmation reused the original observation. Chromium saw one
observed cancellation and returned from the saved task. TypeScript and
eleven focused component checks passed.

Device and assistive-technology review, external provider qualification and
production backup and restore remain open.


## 2026-11-26 — Native archive and restore fixture

The native Chromium journey opened an unconfigured Chat, inspected the installed workflows, archived its session and restored it from Archived. A disposable format-1 installation from pre-Chat commit `140bb61` preserved the archived transcript and its index after upgrade, restart, offline backup and restoration. The historical upgrade target still references `faf4644`, which is absent from this checkout. The native browser suite also reproduced the same nine manual-journey failures at `140bb61` and with Chat installed.

## 2026-11-26 — Task draft corrections

For S16/S28 the HTTP and SQLite fixture preserved the workflow binding and the draft lifecycle after a reviewed text correction. A viewer received no review. A repeated confirmation returned the same revision and a stale proposal conflicted. Unit checks covered generated and custom channel payloads, invalid fields and sensitive source text. Chromium reviewed both texts, saved the correction, checked the resulting task via HTTP and reopened it in Tasks.


## 2026-11-26 — PR 418 across three local SCM adapters

The same authenticated Chat-to-execution journey passed for GitHub, Bitbucket Cloud and Bitbucket Data Center against loopback HTTP fixtures. Each exposed its own metadata and immutable diff route. A viewer made zero SCM requests, a changed head invalidated the initial review and a confirmed replacement returned one analysis and its execution ID. Replaying the confirmation made no further model call. The fixtures recorded zero SCM writes. This evidence is limited to simulated providers.


## 2026-11-26 — Task environment preparation

For S16 an administrator reviewed the saved task, environment definition and workflow version. The HTTP/SQLite and Chromium journeys used a simulated container daemon and observed matching readiness. Repeated confirmation delivered the same receipt. A stale proposal conflicted, an operator received no build action, and the task still had zero executions. Unit checks rejected unsafe or oversized definitions and mixed start/build intents.

## 2026-11-26 — Reviewed task authorization

S37 passed targeted Go unit tests and authenticated HTTP/SQLite integration.
The review bound the saved task and authorization revisions, mode, workflow
version and tool scope. An operator was denied, a concurrent native change
invalidated the proposal, and replay returned the same receipt. The running
fixture accepted only a reduction. Chromium verified the new record and found
the same current mode in the task's Settings & access while the task remained
a draft. TypeScript, eleven focused component checks and OpenAPI parsing passed.

## 2026-11-26 — Reviewed current budget increases

For S38, Go tests verified exact micro-unit amounts, actor and scope binding,
stale ledger and definition conflicts, and the UTC month boundary. With a
real SQLite ledger and a fixture model, authenticated HTTP verified one native
raise and audit event across repeated confirmation. Chat observed the original
run resume in one fixture and reported a different applicable budget blocking
it in another. Chromium confirmed 2.004005 USD, checked the stored allowance
and the separate default for new tasks, and returned from Models to the review.

## 2026-11-26 — Reviewed replica policy

S39 passed unit checks for exact counts, template limits, policy selection
and confirmation binding. Authenticated HTTP and SQLite observed three fixed
replicas through the engine after review, preserved a manual scale made after
another proposal, drained only the selected node at zero and saved one new
version for the autoscale ceiling on a stopped workflow. Viewers and out-of-policy
counts received no review. The affected Go packages, TypeScript, 14 component
checks, OpenAPI parsing, `make lint` and `git diff --check` passed.
Chromium confirmed both effects and restored focus on return from the selected
node in the workflow canvas.

## 2026-11-26 — Existing project settings

S40 passed the project settings unit and authenticated HTTP/SQLite checks
against a registered local Git fixture. A partial preference change used the
existing source and preserved its checks. A later checks review conflicted
after a native edit. A fresh plan recorded the exact replacement once while
preserving the new preference and the same project and commit. Unchanged
source paths and commands stayed out of the transcript.

## 2026-11-26 — Reviewed issue intake controls

S41 passed the typed consent and safe-query unit checks. Authenticated HTTP
and SQLite verified a native pause with the stored consent and existing task
reference, a failed resume after a workflow edit, then a successful resume
with the new workflow version and scope. The operator role received no review.
Repeated confirmation left one native pause and one resume audit. Chromium
verified both states, the fresh consent under the local fixture actor and focus
restoration from the workflow's Triggers section.

## 2026-11-26 — Reviewed reusable workflow environment

For S43, Go checked exact version and hash binding, rejection of force or
mixed task intents, and credential-shaped definition redaction. Authenticated
HTTP and SQLite used a fixture daemon to verify successful and failed native
builds, zero builds from a stale or viewer request, one operator audit after
confirmation and reuse of the ready matching definition. The workflow stayed
stopped. Chromium passed the task and workflow environment journeys and
returned from the workflow's Environment settings to the same review.

## 2026-11-26 — Session continuity and scope

Authenticated HTTP and SQLite tests exercised a task draft with multiple
registered Git repositories and rejected confirmation after a project changed.
A separate execution test cancelled a selected delegated child, recorded the
request once and observed settlement while its parent remained active.

The inventory follow-up test selected the first workflow from the order shown
in the same conversation. The role-change integration reopened a stored
review as the same principal with fewer permissions. The unit test checked
that the filtered conversation also omits restricted data from the next
model request.

Chromium exercised full generated titles in the desktop rail and in a
375-pixel touch drawer. It verified single-line overflow, pointer access to
the preview, keyboard dismissal and focus retention. The reduced-motion
journey checked the same session without horizontal page overflow.

## 2026-11-26 — Console regression comparison

The full Chromium fixture run at `16fa3c0` recorded 190 passes, 18 failures
and seven skips. The pre-Chat checkout `140bb61` recorded 159 passes, 18
failures and seven skips. The eighteen failing test names matched exactly.

The final `make test` at `6801e13` passed the Go suites, 40 Python tests,
web type-check and all 856 Vitest cases across 140 files. The stale-model
settings test waited for the provider option and verified that Save was
enabled before exercising the conflict.

After formatting the session-title fixture, `make lint`, `make build`,
Playwright type-check and all 33 Chromium Chat journeys passed at `796138a`
in a clean checkout. The browser and fixture services shared an isolated
loopback network. The documentation check resolved 37 added local links,
and the OpenAPI document resolved all 432 references. External SCM accounts,
production OIDC and physical assistive technologies still require separate
qualification.

## 2026-11-26 — Role changes in Recents and Archived

For S20, authenticated HTTP requests to the same SQLite-backed history
returned one pending catalog decision as an administrator and zero as the
same principal with the operator role. Both results held after archiving
the conversation. A legacy SQLite index containing only expiry times also
preserved an operator's eligible review. Unit checks covered mixed roles,
expiry at the exact boundary and a task watch that still required attention.
Component checks switched roles with a list request held open and verified
that the previous decision indicator disappeared in both views.

The S11 Chromium journey followed a running task in one conversation and
created a single catalog version of **Release reader** in a second one.
The task completed after the console closed. Recents reported one unread
success, and reopening the first conversation led to the matching task
result. A second Chromium journey archived an active watch, found its unread
result in Archived and restored the conversation.

All 33 Chat Chromium journeys passed with local fixtures. The final
`make test`, `make lint` and `make build` passed, including 858 web tests.
The first full Go run recorded failures in the budget-resume and trigger-retry
tests. Both passed on a focused rerun and in the subsequent full suite.

## 2026-11-26 — Conversational resource discovery

- **S44–S45.** The Go unit tests exercise exact IDs, name matches, Portuguese and English choices, ambiguous labels, result limits and unsafe labels. Authenticated HTTP and SQLite tests reopen a conversation containing two identically named workflows and select the original start operation. Another session cannot select those candidates. Additional cases cover an incomplete inventory, a removed target, and a workflow replaced by another with the old ID as its display name. The latter cannot receive the original node guidance.
- **Nested choices.** With two pending approvals on a running task, a title fragment selects the intended approval and preserves the task ID and proposed decision. A second conversation selects the same approval after it expires and receives no review for its still-pending sibling. The transcript displays the approval title and ID during discovery. The question text appears when reviewing the selected request.
- **S46–S47.** The SCM and HTTP fixtures exercise discovery across configured repository connections, ambiguous and missing PR numbers, partial coverage, stale connection/reviewer selections, multiple eligible reviewers and a saved reviewer that requires a separately reviewed start. An additional HTTP regression supplies a repository name that the fixture model omits. Only that repository is queried. An unrecognized link causes a clarification before any SCM call. A provider 404 establishes absence only after the same connection demonstrates PR-list access. The tests distinguish metadata lookup from analysis and remote publication.
- **Chromium.** One journey reloads a numbered workflow search and chooses by name without a configured model. Another finds PR #418 in two fixture repositories and selects one with “o do mobile checksum”. Both repositories receive metadata reads. The chosen repository receives one diff read after confirmation, and the fixture records zero remote writes.

At implementation commit `072c5e9`, `make lint`, `make build` and `make test`
passed in a clean checkout, including 858 web tests across 140 files. All
34 Chat Playwright journeys passed in Chromium with a disposable backend
and local fixtures. OpenAPI parsed as 3.1.0 and includes the discovery message
state. The documentation link check found 38 added local links and zero
unresolved paths. Two earlier full runs encountered intermittent web test
failures in SharedEnvironmentsSection (selection timeout) and TaskEntryFlow
(workflow preselection during delayed project discovery). Both passed
on focused reruns and in the final full suite. Live SCM accounts remain
outside this qualification.

## 2026-11-26 — Session navigation, drafts and manual titles

The manual title editor now supersedes the console title-retry action in the
earlier S26 evidence. The HTTP suite checks owner isolation, idempotent saves,
stale and invalid titles, recency and the indexed title. The archive HTTP test
rejects a new message until restore. Component tests exercise title search
past the first page and both submission shortcuts.

In Chromium, `chat-sidebar.spec.ts` follows a long title by hover and keyboard,
renames and archives it from another conversation, preserves that draft and
opens a search result on a 375px touch viewport. `chat-session.spec.ts` follows
a task in one chat while creating an agent in another and reads the result
after returning. These checks use the local fixture installation.

## 2026-11-26 — Reviewed PR publication in local fixtures

For S48, the Chromium fixture resolves duplicate PR numbers, shows the selected
repository’s pinned diff, runs analysis and publishes an explicitly selected
subset of draft comments. It exercises a changed head and reconciliation after
a lost response. The HTTP tests cover authorization, a revoked grant, invalid
selections and per-comment receipts. GitHub publication was exercised against
a local fixture. Bitbucket Cloud and Data Center fixtures cover diff inspection
and analysis. Their inline publication remains open.

## 2026-11-26 — Model-driven task queries (S06a)

- Chat unit tests exercise the provider tool envelope, linked observations, sequential comparisons, invalid arguments, unknown or repeated invocations, the read limit, truncated output and unsafe answers.
- `TestChatQueriesTasksThroughModelAndSQLite` crossed authenticated HTTP, SQLite, the task runner and a fixture function-calling provider. With 56 tasks, all matching rows were beyond the first 50. The test covered a contextual list, a count, positive and negative existence checks, a task that had finished before its draft status caught up, and an unreadable record. Only projected task data reached the provider.
- All 39 Chat Chromium journeys passed on the disposable installation. One sends `/inspect tasks` and then asks “Quantas tarefas foram finalizadas com sucesso?” within the same conversation. The second answer uses the tool's total. Provider decisions and synthesis were scripted locally for repeatability.
- An additional local experiment sent the three Portuguese questions through the turn runner and Ollama's `llama3.2:latest` with synthetic task observations. In the final run the answers reported two successes, no running tasks, and the two successful task titles. For the yes/no question the model chose a filtered list instead of `exists`. Earlier runs also produced invalid arguments. The mode mismatch failed the local probe's exact-mode assertion despite a correct user-facing answer. In a separate navigation probe the same model invoked the planner but confused the budgets and prices destinations. These observations distinguish the tool contract from a particular model's selection accuracy. The configured hosted Gemini model was not exercised by this experiment.

## 2026-11-26 — Task questions through the configured Gemini

On the local installation, the selected `gemini-3.6-flash` answered three Portuguese requests in one authenticated Chat conversation. Its count was two successful tasks, its current running count was zero, and its list contained the two successful task IDs in last-update order. The native Tasks view showed twelve records and confirmed the statuses, IDs and order. The abbreviated list request used the original wording, including its typo.

Follow-up regression tests cover the prior visible answer reaching the model alongside its verified task snapshot, a bounded combined answer, legacy records with unknown provenance, and exclusion of unsafe text and review material.

## 2026-11-26 — Native conversation operations

- The catalog unit tests exercise all 31 operation schemas, their typed proposals and rejected arguments. Turn tests cover isolated proposals, bounded correction, rejecting mixed read/write calls and restricting follow-up reads after an observation.
- The HTTP and SQLite agent-creation journey receives a native function call, verifies that the catalog remains unchanged until confirmation and checks that repeats produce one catalog version. All 39 existing Chromium Chat journeys passed using the native-function fixture.
- On the configured local Gemini, a two-turn Portuguese query first returned the two successful tasks. “E quais falharam? Utilize o mesmo padrão de resposta” returned the three failed tasks in last-update order, with titles and IDs matching the Tasks view. A separate navigation request for spending limits returned the Budgets link.

## 2026-11-28 — Workflow approval profiles (S60)

- The workflow editor saves Manual, Assisted or Automatic with the graph version. Chromium saved an Automatic default, started a task with that version and reduced it to Assisted and Manual while an explicit human workflow gate was waiting. A separate Chromium journey selected Assisted in Chat and then Manual in Tasks and read the same record from the API.
- `TestChatUpdatesOnlyTheWorkflowProfile` exercised a reviewed Chat update of the workflow default through HTTP. The graph retained its name, extension fields, task entry, tool grants and path constraints. The model fixture supplied the workflow ID and the requested profile.
- `TestAssistedWorkspaceEditsRespectWorkflowPathsAndLiveReduction` exercised repeated local writes through the gateway. The inherited profile admitted edits to the granted path, denied the other path and requested human approval after a live reduction to Manual. The authorization record identifies the workflow revision, scope, actor and origin of the selection. A missing record on a newly admitted execution denies dispatch.
- `TestReviewedMultiRepositoryDeliveryRecoversOriginalPR` exercised Assisted through the gateway, persistent store, local bare Git remotes and an SCM provider fixture. The workflow grants covered push and PR creation on named connections. A human approved the exact candidate. The provider lost a creation response, two reconcilers retried and the fixture recorded one PR. An unbound connection, changed candidate and revoked workflow did not admit another write.
- At initial acceptance, multi-repository delivery also required candidate review. The Automatic profile now uses the verified combined state as described below. Unattended tool calls use the admitted repository binding with a pinned destination. A legacy singular connection suggestion alone supplies insufficient scope.

### Automatic multi-repository delivery

- `TestMultiRepositoryDockerTask/automatic` admitted the workflow's Automatic default through the task API without a `review.request` grant. A native agent edited three Docker-mounted checkouts. The joint check failed on mismatched code, then passed on the final commits. The controller pushed each branch and opened a PR against each configured base through local SCM fixtures. The task reached `succeeded` with three confirmed PRs and no human review. The existing supervised `complete` scenario passed in the same run.
- `TestAutomaticMultiRepositoryDeliveryRecoversOriginalPR` exercised a sibling commit changing during provider verification, an unchanged checkout, concurrent retries after a lost PR creation response, a live reduction to Assisted and workflow grant revocation. The provider recorded one PR per changed repository. `TestAutomaticDeliveryHonorsRequiredConnectionApproval` verified that a separately required connection approval still blocks PR creation.

## 2026-11-28 — Data Center line publication (S48)

The Chromium journey in `web/e2e/chat-session.spec.ts` exercised a configured workflow, saved Data Center connection, authenticated Chat and local SCM HTTP provider. The disabled connection offered analysis only. After the admin enabled publication, the operator selected one draft comment, confirmed and reopened the session after a lost provider response. Reconciliation found the marked comment at the original file, side, line and commit pair. The fixture observed one POST. The GitHub duplicate-PR browser journey also passed. SCM unit tests cover moved files, unchanged lines, mismatched revisions and pending receipts. This qualifies the fixture. No live provider was used.

## 2026-11-28 — Channel-bound task input corrections (S49a)

`TestChatChannelChoiceBindsOneRecipientAndPayload` exercised keep, replace and default through authenticated HTTP, the session store and the task manager. It checked the owner’s sealed selection, denied a viewer, refused credential-shaped JSON, refused the old digest and confirmed exactly one draft revision on replay. The task remained a draft. `TestRoutePreservesDraftBindingsAndRequiresAnEligibleRecipient` covered incompatible types, routing conditions and malformed replacements. Chromium reloaded the chosen replacement before confirmation and verified both the new receiver and the unchanged explicit result agent through the native API.

## 2026-11-28 — Selected shared generation cleanup (S54a)

The Chromium journey in `web/e2e/chat-cleanup.spec.ts` reviewed two initially eligible generations and added a native workflow reference to one before confirming. Its receipt showed that generation in use and its sibling removed. Reopening Chat retained both receipts. An independent cleanup preview returned the surviving reference and the missing sibling. This used SQLite and the browser harness’s simulated Docker CLI. `TestCleanupReviewedMatchesGenerationUnderLease` exercises a replaced generation record and verifies that it survives the stale review.

## 2026-11-28 — Protected approval evidence (S52)

The HTTP/SQLite test `TestChatProtectedApprovalUsesNativeRoleAndPrivateEvidence` inspected and rejected pending tool, delegation, environment and task-environment requests. The native service recorded the reviewed operation ID. An operator could not prepare an environment decision, a viewer could not fetch the evidence and the stored conversation omitted the private detail. Unit tests checked role selection, unexpected answers and nested credential-shaped JSON. Approval of a prepared environment reuses the native eligibility checks. Chromium opened a tool request inside Chat, inspected its arguments, verified the request was still pending, rejected it and reopened the recorded decision. Application review previews remain a separate gap.

### S50a — Reviewed catalog parameter removals

The authenticated adoption test declines one review, confirms another twice and submits a stale proposal. SQLite retains the sibling's pin, the selected node's remaining override and its local instructions. Unit tests bind the sorted removal list to the review digest and reject unrelated definition changes. In Chromium, the operator reopened the review before confirming. The card displayed the obsolete parameter name without its value, and an independent graph read verified the saved result. [Adoption API test](../../../server/internal/api/chat_adoptions_test.go) · [Browser journey](../../../web/e2e/chat-session.spec.ts)

### S54a — Discover shared generations before selecting cleanup targets

The Chromium cleanup journey started with a read-only question and displayed both eligible generation IDs from the native dry run. The operator then requested a separate review by ID. The HTTP/SQLite tests exercised empty inventory, reader and operator restrictions, a reopened conversation after the same administrator became an operator, and an unreadable generation record. The mixed-read test verifies both turn runners retain the stricter role when an answer also uses task inventory. Unit tests cover continuation across pages, partial verification and exclusion of missing resources. [Query tests](../../../server/internal/chat/generation_query_test.go) · [Authenticated API test](../../../server/internal/api/chat_generation_query_test.go) · [Chromium journey](../../../web/e2e/chat-cleanup.spec.ts)

### S50b — Publish a grant and adopt it on one node

The authenticated HTTP/SQLite journey checked administrator-only access, separate catalog and graph revisions, stale proposals and repeat confirmation. Unit tests checked preservation of omitted grant restrictions, explicit clearing of a scope, ambiguous grant names, invalid arguments and digest integrity. Chromium compared both permission lists in each review, reopened the adoption card and independently read both node pins and grants from the saved workflow. [API journey](../../../server/internal/api/chat_catalog_grants_test.go) · [Grant unit tests](../../../server/internal/chat/catalog_grants_test.go) · [Chromium journey](../../../web/e2e/chat-session.spec.ts)

The lagging-pin journey published v3 from v2 for a node still on v1. Chromium verified the v2 permission in the publication card, the v1 and v3 permissions and intervening description in the adoption card, and the original workflow revision after decline. HTTP/SQLite also rejected confirmation with a missing required parameter, accepted the reviewed supplied value and preserved the peer node. Restricted roles could not fetch the catalog comparison. Only changed setting names enter the transcript. The protected comparison reads the reviewed immutable definitions with browser caching disabled. [Cumulative comparison](../../../server/internal/chat/catalog_settings_test.go) · [Authenticated journey](../../../server/internal/api/chat_catalog_grants_test.go) · [Browser fixture](../../../web/e2e/chat-session.spec.ts)

### S50c — Add a catalog reviewer to an existing workflow

Chromium reopened a pending review, displayed the selected agent’s permissions and confirmed the new event-driven node. From that conversation the administrator requested a permission change for the newly added node, published the catalog version, and opened a separate adoption review. A second conversation adopted the version first. The original review reported a conflict. Independent API reads verified the exact node pin, the sibling and input channel after both saves. The HTTP/SQLite test also covered administrator authorization, optional parameter overrides, occupied IDs, stale confirmations and replay. [API journey](../../../server/internal/api/chat_add_catalog_node_test.go) · [Browser journey](../../../web/e2e/chat-session.spec.ts)

### S49 — Delivery evidence for unchanged repositories

With three Git checkouts in the Docker task fixture, the task service identified every repository as unchanged. The Chat progress projection carried that result for each alias without attaching a PR number. Unverified delivery remains a separate outcome. The operator action to retry one repository from Chat is still open. [Docker integration](../../../server/internal/api/task_repositories_test.go) · [Projection cases](../../../server/internal/chat/repository_evidence_test.go)
