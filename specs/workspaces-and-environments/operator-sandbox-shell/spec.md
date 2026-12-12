---
id: ENV-011
title: Operator Sandbox Shell
summary: Let an authorized operator open an interactive shell in a paused agent's Docker sandbox on a local installation, brokered by weftd so no daemon credential leaves it, with a checkpoint before the session and audited, attributed changes.
status: deferred
scope: [weft sandbox shell command, weftd-brokered interactive exec, one-use session ticket, paused-node precondition, pre-session checkpoint, session limits, change attribution, console command display, local-only enablement]
risk: high
risk_domains: [sandbox daemon credential exposure, interactive code execution outside the tool gateway, unattributed workspace changes, capacity bypass on suspended sandboxes, exposure on a non-local installation]
reversibility: Off by default behind an installation setting. Disabling it closes open sessions and removes the console entry; no stored contract of other features changes.
change_surfaces: [server/cmd/weft, server/internal/api, server/internal/tools/sandbox_docker.go, server/internal/engine, server/internal/workspace, server/internal/workspacejournal, server/internal/config, server/internal/domain, web/src/components/NodePanel.tsx, docs]
contracts: [weft sandbox shell command, shell ticket and session endpoints, sandbox.shell_opened and sandbox.shell_closed events, operator_shell attribution, installation setting for the feature]
review_policy: Maintainer review of the spec, open decisions and matrix before tests or implementation. Independent security review before delivery.
navigation: [specs/README.md, specs/workspaces-and-environments/operator-sandbox-shell/matrix.md]
documentation: Update docs/sandbox-runtime.md, docs/security.md, docs/standalone.md and the console guide with the approved behavior when delivered.
authority:
  granted: [draft specification, matrix, index]
  withheld: [implementation, commit, push, deployment, release]
dependencies: [ENV-003, ENV-004, ENV-005, ENV-006, ENV-010, OPS-002]
---

# Operator Sandbox Shell

When an agent gets stuck in its sandbox, the operator today can read its files
and Git state (ENV-002) and preview its application (ENV-004), but cannot look
around inside the container. A shell in the sandbox shortens that diagnosis.

The maintainer recorded this as a far-future feature, limited to local
installations. This specification keeps the design so the security
constraints are settled before any code exists.

## Current behavior

- **Containers.** Each Docker-isolated replica runs in a long-lived container
  named `weft-sbx-<graph>-<node>-<replica>`, labelled `weft.sandbox=true`,
  `weft.graph` and `weft.node` (no replica label). It runs as the image's
  user with all capabilities dropped, `no-new-privileges` and `--network none`
  by default. Commands run through `docker exec` without a TTY
  (`server/internal/tools/sandbox_docker.go`, `server/internal/app/app.go:554-586`).
- **Daemon access.** In Compose, `weftd` reaches the dedicated
  `sandbox-daemon` at `tcp://sandbox-daemon:2376` with client certificates
  mounted read-only into `weftd` only. Possession of those certificates is the
  only control over the daemon, which is shared by all graphs (ENV-005).
- **Native profile.** No dedicated daemon is configured. A node asking for
  Docker isolation uses whatever the user's Docker CLI reaches; other nodes
  run as host processes, which are not a sandbox (`docs/standalone.md`).
- **Kubernetes.** Exec is granted only to the controller service account and
  is not interactive (ENV-010).
- **Suspension.** An idle container is stopped after 5 minutes by default and
  resumed only when a new turn re-admits it through capacity and policy
  checks (ENV-006). `docker exec` into a stopped container fails.
- **Attribution.** The workspace journal attributes changes observed during a
  tool call to that execution, and anything else as `unknown` (ENV-003). A
  person's edits inside the sandbox would appear as `unknown`.
- **Human access today.** ENV-004 gives HTTP access to an application port
  through the protected preview gateway, with a one-use exchange token and no
  credential in URLs. There is no shell.
- **CLI.** `weft` authenticates with `WEFT_URL` and `WEFT_TOKEN` and runs no
  local process.

## Threat model

- **Daemon credentials.** Showing a raw `docker exec` command would require
  handing the operator the daemon's client certificates, which control every
  sandbox and the daemon itself. The certificates never leave `weftd`.
- **Code execution outside the gateway.** What a person types is not checked
  by grants or recorded as tool calls. The shell must add no privilege the
  agent does not have: same user, same capabilities, same network policy, no
  extra mounts or environment.
- **Mixed changes.** A person and an agent editing the same workspace at once
  produce changes no one can attribute. The node is paused first, and changes
  made in the session are attributed to the operator.
- **Exposure.** A shell endpoint reachable from a network is a remote
  execution service. It is enabled only on local installations.
- **The container belongs to the agent.** The agent controls the workspace,
  files it can write in the image, and everything printed to the terminal.
  Its output can carry terminal escape sequences that write the clipboard,
  plant links or change the title, and its files can include shell startup
  scripts or binaries early on `PATH`. The operator's terminal and the shell
  that opens are both treated as exposed to that content.
- **Leftovers.** Processes started in the session can outlive it, and changes
  outside the workspace persist into later turns. The container is recreated
  after every session.

## Behavior and invariants

### Enablement

- An installation setting enables the feature; the default is off.
- weftd refuses to start with the setting enabled unless it runs the native
  profile, whose API listens on a loopback address (D-04). In Compose, weftd
  listens on a non-loopback address inside its container and cannot verify
  the host port binding, so Compose is not eligible.
- In the native profile, Docker sandboxes use the developer's own daemon, so
  brokering protects no daemon certificate there. It still gives one audited
  path, attribution and the session controls below.
- The feature covers Docker-isolated replicas only. Process isolation has no
  sandbox to enter, and Kubernetes is excluded.

### Who and when

- Opening a shell needs the admin role (D-01).
- The node must be paused. A shell request for a running node is refused
  with a message to pause it first. Resuming a node with an open session is
  refused until the session closes.
- One session per replica at a time.
- A suspended container is started through the same admission path as a
  turn: capacity reservation and policy checks (ENV-006). If admission waits
  or fails, the shell request reports that.

### Brokered session

- `weft sandbox shell <graph> <node> [--replica N]` asks the API for a
  one-use session ticket, valid for one minute and bound to the caller,
  graph, node and replica. It then opens a WebSocket to weftd with that
  ticket in a header, never in the URL.
- weftd runs `docker exec -it` with its own daemon credentials and relays the
  terminal stream. The exec adds no `--user`, `--privileged`, capability or
  mount. Its environment is the container's base environment only: none of
  the per-call variables or credentials that agent commands may receive.
- The shell starts as `sh` with no startup files and a fixed `PATH` of system
  directories, so files the agent planted in the workspace or home directory
  do not run on open.
- The CLI filters terminal escape sequences that write the clipboard, create
  hyperlinks or change the window title before writing output to the
  operator's terminal.
- While a session is open, the idle suspension timer is held. Capacity stays
  reserved until the container is recreated after the session.
- Sessions end after 15 minutes idle or 60 minutes in total (D-03), when the
  operator exits, or when an administrator closes them.
- When a session ends, for any reason, weftd removes the container and
  creates it again from the same image and workspace mount before the node
  can resume (D-05). This ends every process started in the session,
  including background ones, and discards changes outside the workspace.
  Processes the agent left running are ended the same way.

### Checkpoint and attribution

- Before the shell opens, weftd takes a workspace checkpoint with the existing
  mechanism, so the agent's workspace before the session can be restored.
  The checkpoint covers the workspace only; the container recreation covers
  the rest.
- Changes observed in the workspace during the session are attributed
  `operator_shell` with the session id and actor.
- When the session closes, weftd records a summary: changed path count and
  the new workspace fingerprint. When the node resumes, the agent's next turn
  is told, as data, that an operator session changed the workspace.

### Console

- The replica details in the node panel show, for admins and Docker replicas
  only, the `weft sandbox shell` command to copy, the precondition (node
  paused) and any open session with its operator and age.
- The console shows no Docker command, certificate, ticket or daemon address.
- A browser terminal is excluded.

### Audit

- `sandbox.shell_opened` and `sandbox.shell_closed` record actor, graph, node,
  replica, session id, checkpoint id, reason for closing, duration and the
  change summary.
- Keystrokes and terminal output are not recorded (D-02).
- A refused request, for example for a running node or a missing role, is
  audited with its reason.

## Acceptance criteria

### AC-001 — Off by default and local only

Without the setting, every shell request is refused. With it, weftd refuses
to start outside the native profile or on a non-loopback API address.
Process and Kubernetes replicas are refused.

### AC-002 — Admin only, paused node, one session

A viewer or operator gets `403`. A request for a running node is refused with
the pause instruction. A second session for the same replica is refused.
Resuming a node with an open session is refused.

### AC-003 — Credentials never leave weftd

The ticket is one-use, expires after one minute and is bound to the caller
and replica. It never appears in a URL. No response, console view or CLI
output contains a daemon certificate, address or Docker command.

### AC-004 — No added privilege and a clean shell

Inside the session, the user, capabilities, `no-new-privileges`, network
policy and mounts equal those of the agent's commands. The environment is
the container's base environment, with no per-call variables or credentials.
The shell runs no startup file and uses the fixed `PATH`. The CLI removes
clipboard, hyperlink and title escape sequences from the output.

### AC-005 — Suspended sandboxes go through admission

A shell request for a suspended replica starts its container through the
turn admission path, reserving capacity. Without capacity, the request
reports the wait or refusal and the container stays stopped.

### AC-006 — Checkpoint and attribution

A checkpoint exists before the shell opens. Workspace changes during the
session are attributed `operator_shell` with the actor. The close event
carries the change summary, and the next turn after resume is told about the
session.

### AC-007 — Session limits and cleanup

Sessions close at 15 minutes idle and 60 minutes total, on exit, and when an
administrator closes them. The idle suspension timer is held during a
session. After every session, the container is recreated before the node can
resume: no process from the session survives, and files outside the
workspace are back to the image's state.

### AC-008 — Console shows the command only

For an admin and a Docker replica, the node panel shows the `weft sandbox
shell` command and session state. For other roles or isolation modes, it
shows nothing. No Docker command or credential is shown.

### AC-009 — Audit

Opening, closing and refused requests emit events with actor, replica,
session id and reasons. No keystroke or output is recorded.

## Decisions

All decisions are open and need the maintainer.

| Decision | Proposal | Alternatives |
| --- | --- | --- |
| D-01 — role | Admin only. | Operator. |
| D-02 — session content | Record metadata only, no keystrokes or output. | Record the terminal stream with redaction. |
| D-03 — limits | 15 minutes idle, 60 minutes total. | Configurable without bounds. |
| D-04 — local detection | Native profile only. | Also allow Compose with an explicit local-only declaration, which weftd cannot verify. |
| D-05 — cleanup after a session | Recreate the container from its image and workspace mount. | Kill only processes started during the session and keep the container. |

## Explicit exclusions

- Cloud sandboxes, remote installations and any networked exposure.
- Kubernetes replicas and process isolation.
- A terminal in the browser.
- Shells in review or preview containers (ENV-004).
- Running as root or with any privilege the agent lacks.
- Implementation, commit, deployment and release in this review increment.

## Edge, failure, compatibility and recovery scenarios

- **weftd restarts during a session.** The relay ends with the exec process.
  On recovery, the session is recorded as closed with reason `restart`, and
  the container is recreated before the node can resume.
- **The operator's connection drops.** The session closes after the idle
  limit at the latest, and the exec process ends.
- **The container is removed while a session is open.** The session closes
  with reason `sandbox_removed`.
- **The operator damages the workspace.** The pre-session checkpoint can be
  restored before resuming the node.
- **Compatibility.** No behavior changes while the setting is off.

## Reconciliation

- [Behavior and oracle matrix](./matrix.md).
- On delivery, reconcile ENV-003 attribution values, ENV-005 access rules,
  ENV-006 admission, the sandbox runtime guide and the security model.

## History

- 2026-12-12: Drafted and revised after an
  independent review: native profile only, container recreation after each
  session, a clean shell and filtered terminal output. Recorded as deferred:
  the maintainer plans it for the far future, local only. D-01 to D-05 open.
