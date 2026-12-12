# INT-010 behavior and oracle matrix

Provenance labels:

- `spec-derived`: proposed intent recorded before implementation, pending
  maintainer review.
- `implementation-aware`: a regression expectation from current API roles,
  task routes and the native profile.
- `external`: the MCP specification for the protocol version Weft implements.

Rows tied to a decision cite it; D-01 to D-04 are open. All verification is
planned; no acceptance evidence has been collected for INT-010 yet.

| Criterion | Scenario | Invariant | Observable oracle | Oracle provenance | Planned verification | Evidence |
| --- | --- | --- | --- | --- | --- | --- |
| [AC-001](./spec.md#ac-001--local-stdio-server-with-no-listener) | Start `weft mcp serve` with an operator token and send initialize, then tools/list | Stdio handshake | The handshake succeeds and exactly the six tools are listed. | spec-derived (AC-001); external (MCP lifecycle) | CLI integration against a test API | Pending |
| AC-001 | Inspect the process's sockets while serving | No listener | No listening socket is opened. | spec-derived (AC-001) | Integration check of open sockets | Pending |
| AC-001 | Any tool call | Provenance header | The test API receives `X-Weft-Client: mcp/<version>`. | spec-derived (AC-001) | CLI integration | Pending |
| [AC-002](./spec.md#ac-002--only-an-mcp-scoped-token-is-served-and-its-scope-is-enforced) | Unscoped admin, operator and viewer tokens; invalid token; API down | Fail closed | Non-zero exit, reason on stderr, no MCP handshake. | spec-derived (AC-002) | CLI integration | Pending |
| AC-002 | The `mcp`-scoped token calls every API route directly | Server-enforced scope | Only the allowlisted routes answer; approval decisions, Chat, message injection, draft deletion and admin routes return `403`. | spec-derived (AC-002, D-04); implementation-aware (route roles) | API integration generated from the route table | Pending |
| AC-002 | Draft created with a spoofed or missing `X-Weft-Client` header, by scoped and unscoped tokens | Origin from the token | `source: mcp` appears only for the scoped token, whatever the header says. | spec-derived (AC-002, AC-005) | API integration | Pending |
| [AC-003](./spec.md#ac-003--identity-endpoint) | `GET /api/v1/identity` with viewer, operator, admin, scoped and OIDC callers, and without credentials | Identity | Name, role and scope match the caller; no digest or token appears; `401` without credentials. | spec-derived (AC-003); implementation-aware (auth identities) | API integration | Pending |
| [AC-004](./spec.md#ac-004--read-tools-return-bounded-metadata) | Seeded tasks with markers in prompts, tool arguments and results, files, credentials and error text | Metadata only | No marker appears in any read tool result. | spec-derived (AC-004) | Integration scanning every result | Pending |
| AC-004 | A task summary longer than the limit, containing instruction-like text | Bounded untrusted text | The text is cut and listed under `untrustedText`. | spec-derived (AC-004) | Unit test of result shaping | Pending |
| AC-004 | More tasks and events than one page | Bounded pages | A page and a next cursor are returned; following the cursor returns the rest without duplicates. | spec-derived (AC-004) | Integration | Pending |
| [AC-005](./spec.md#ac-005--drafts-only-consent-and-start-stay-with-a-person) | `weft_task_create_draft` with a request and a project | Draft only | A draft exists with `source: mcp`; no execution starts; the result has a console link. | spec-derived (AC-005); implementation-aware (prompt draft route) | Integration against `weftd` | Pending |
| AC-005 | Enumerate tools and call each with arguments naming consent, start, cancel and decisions | No consent by a model | No tool performs any of these; task and approval state are unchanged. | spec-derived (AC-005); implementation-aware (TASK-006 consent rule) | Integration | Pending |
| [AC-006](./spec.md#ac-006--local-token-provisioning) | Initialize a native profile | Separate scoped token | `mcp.token` exists with mode 0600 and the `mcp` scope; `admin.token` is unchanged and never read by `weft mcp`. | spec-derived (AC-006, D-02); implementation-aware (native profile file rules) | localinstall integration | Pending |
| [AC-007](./spec.md#ac-007--client-snippets-carry-no-secret) | `weft mcp config` for each client with `WEFT_TOKEN` set | No secret in output | Valid snippet for each client; the token value does not appear. | spec-derived (AC-007) | CLI unit test | Pending |
| [AC-008](./spec.md#ac-008--failures-are-explicit) | API returns `500`; connection drops mid-response; API times out | Explicit failure | A tool error with status or reason; no partial result. | spec-derived (AC-008) | CLI integration with a faulty test API | Pending |
