---
id: INT-005
title: "MCP Connections and Tool Invocation"
summary: "Register MCP endpoints and enforce exact, scoped tool authorization through the gateway."
status: implemented
scope: ["mcp connections and tool invocation"]
navigation: ["specs/README.md","specs/providers-and-integrations/mcp-connections-and-tool-invocation/matrix.md"]
documentation: ["docs/mcp.md","docs/tool-permissions.md","docs/standalone.md"]
dependencies: []
authority:
  granted: [historical documentation]
  withheld: [implementation, deployment, production qualification]
---

# MCP Connections and Tool Invocation

Register MCP endpoints and enforce exact, scoped tool authorization through the gateway.

## Behavior and invariants

- Admins review revisioned HTTP or explicitly configured native stdio connections. Unsupported transport, unavailable endpoints and stale catalogues report actionable failures. A disabled connection can be reviewed for removal without reusing its identity.
- Local stdio connections exist only in the native installation started with
  `weftd --local`. Docker, Compose, Kubernetes and other server or cloud
  installations support only remote MCP over Streamable HTTP with HTTPS. Only
  the native launcher enables local processes; no YAML, environment variable,
  API field or graph setting can turn them on. Servers that only speak stdio
  wait for managed MCP hosting (INT-008).

## Acceptance criteria

### AC-001 — Connection lifecycle and transport

Admins review revisioned HTTP or explicitly configured native stdio connections. Unsupported transport, unavailable endpoints and stale catalogues report actionable failures. A disabled connection can be reviewed for removal without reusing its identity.

### AC-002 — Exact grants and argument scope

Every tool call requires an exact current grant and applicable approval. Connection restrictions validate approved argument values and combinations before credential access or dispatch. Stale policy or catalogue changes require revalidation.

### AC-003 — Quotas and safe history

Connection quotas are shared across callers. Bounded history records approval, result and error with redacted output; authentication, scope and quota failures are distinguishable without replaying mutations.

### AC-004 — Local stdio only in the native installation

Outside the native installation, a connection that declares a local process is
rejected everywhere it can enter or run. The request fails with an error
saying local processes require the native installation, and nothing is
executed:

- creating or editing a connection through the API or console;
- planning or applying installation YAML, including a YAML file exported from
  a native installation;
- discovery or refresh of a connection already stored (for example from a
  restored native backup);
- a tool call through the gateway, which is refused as a denial.

## Explicit exclusions

- Vendor live assurance is INT-007 and PROD-14. Managed server launching is INT-008.

## History

- 2026-10-17 to 2026-10-19. The delivery increments added exact gateway grants, bounded lifecycle and history, explicit stateless transport, argument rules and reviewed native stdio.
- 2026-12-10. AC-004 made explicit the existing rule that local stdio connections are limited to the native installation. Behavior is unchanged; the matrix lists the existing checks and the two gates without a direct test.
- 2026-11-11. PROD-11 reproduced the [MCP authentication browser failure](../../../web/e2e/mcp.spec.ts#L18). The scenario expected generic discovery copy where the contract requires HTTP 401 guidance. With maintainer approval, the scenario now checks that guidance, the unavailable connection and the empty catalogue. [Verification](../../production-readiness/prod-11/evidence.md#mcp-browser-baseline-and-review).

## Reconciliation

- [mcp.md](../../../docs/mcp.md), [tool-permissions.md](../../../docs/tool-permissions.md), [standalone.md](../../../docs/standalone.md).
- [Behavior and oracle matrix](./matrix.md).
- [Historical evidence](./evidence.md).
