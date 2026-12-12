# ENV-011 behavior and oracle matrix

Provenance labels:

- `spec-derived`: proposed intent recorded before implementation, pending
  maintainer review.
- `implementation-aware`: a regression expectation from current Docker
  sandbox, admission, checkpoint and journal behavior.

Rows tied to a decision cite it; D-01 to D-05 are open. The specification is
deferred. All verification is planned; no acceptance evidence has been
collected for ENV-011 yet.

| Criterion | Scenario | Invariant | Observable oracle | Oracle provenance | Planned verification | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| [AC-001](./spec.md#ac-001--off-by-default-and-local-only) | Shell request with the setting off | Off by default | Refused; no exec is started on the daemon. | spec-derived (AC-001) | API integration | Pending |
| AC-001 | Setting on in Compose; setting on with a non-loopback address | Native profile only | weftd refuses to start and names the setting. | spec-derived (AC-001, D-04) | Config validation test | Pending |
| AC-001 | Shell request for a process-isolated and a Kubernetes replica | Docker only | Refused with the isolation mode as reason. | spec-derived (AC-001) | API integration | Pending |
| [AC-002](./spec.md#ac-002--admin-only-paused-node-one-session) | Viewer, operator and admin request a shell for a paused node | Admin only | `403`, `403`, ticket issued. | spec-derived (AC-002, D-01) | API integration | Pending |
| AC-002 | Admin requests a shell for a running node; a second session; resume during a session | Preconditions | Each is refused with its reason and audited. | spec-derived (AC-002) | Engine and API integration | Pending |
| [AC-003](./spec.md#ac-003--credentials-never-leave-weftd) | Reuse a ticket; use it after one minute; use it for another replica or caller | One-use bound ticket | Each attempt is refused. | spec-derived (AC-003) | API unit and integration tests | Pending |
| AC-003 | Scan API responses, console views and CLI output during a session | No credential exposure | No certificate, daemon address, Docker command or ticket in a URL appears. | spec-derived (AC-003); implementation-aware (certificates mounted only in weftd) | Integration scanning outputs; Vitest view test | Pending |
| [AC-004](./spec.md#ac-004--no-added-privilege-and-a-clean-shell) | Inside the session, read `id`, capability sets, `no_new_privs`, network interfaces, mounts and environment | No added privilege | User, capabilities, flags, network and mounts equal an agent `shell.exec`; the environment has no per-call variable or credential. | spec-derived (AC-004); implementation-aware (sandbox run flags and per-call `-e`) | Docker integration comparing both | Pending |
| AC-004 | Agent planted `.profile`, `.bashrc`, `ENV` and a `ls` binary in the workspace and home | Clean shell | Opening the shell runs none of them; `ls` resolves to the system binary. | spec-derived (AC-004) | Docker integration | Pending |
| AC-004 | A workspace file whose content includes OSC 52, OSC 8 and title escape sequences is printed with `cat` | Filtered output | The operator's terminal receives none of those sequences. | spec-derived (AC-004) | CLI unit test of the output filter | Pending |
| [AC-005](./spec.md#ac-005--suspended-sandboxes-go-through-admission) | Shell request for a suspended replica with capacity, then without | Admission | With capacity, a reservation is recorded and the container starts; without, the request reports the wait and the container stays stopped. | spec-derived (AC-005); implementation-aware (ENV-006 resume path) | Engine integration with a capacity fixture | Pending |
| [AC-006](./spec.md#ac-006--checkpoint-and-attribution) | Open a session, change two files, close, resume the node | Checkpoint and attribution | A checkpoint precedes the session; changes are attributed `operator_shell` with the actor; the close event counts two paths; the next turn's input mentions the session. | spec-derived (AC-006); implementation-aware (checkpoints and journal) | Workspace and engine integration | Pending |
| [AC-007](./spec.md#ac-007--session-limits-and-cleanup) | Idle past 15 minutes; active past 60 minutes; operator exits; admin closes | Session limits | The session closes with the matching reason. | spec-derived (AC-007, D-03) | Integration with a fake clock | Pending |
| AC-007 | During a session, start `nohup sleep` and write `/tmp/marker` and `~/marker`; close; resume | Cleanup | The container is recreated before resume; no process from the session runs; neither marker exists; the workspace is intact. | spec-derived (AC-007, D-05) | Docker integration | Pending |
| AC-007 | Session open longer than the idle suspension timeout | Idle timer held | The container is not stopped during the session. | spec-derived (AC-007); implementation-aware (5-minute idle stop) | Engine integration with a fake clock | Pending |
| [AC-008](./spec.md#ac-008--console-shows-the-command-only) | Node panel for admin with a Docker replica; for an operator; for a process replica | Command display | Only the first shows the `weft sandbox shell` command and session state. | spec-derived (AC-008) | Vitest component tests | Pending |
| [AC-009](./spec.md#ac-009--audit) | Open, close and refused requests while typing a marker string in the shell | Metadata-only audit | Events carry actor, replica, session id and reasons; the marker appears in no event. | spec-derived (AC-009, D-02) | Event log integration | Pending |
