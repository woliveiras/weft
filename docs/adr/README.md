# Architecture decision records

| # | Decision | Status |
|---|---|---|
| [0001](0001-go-control-plane.md) | Go for the control plane | Accepted |
| [0002](0002-reconciler-and-leases.md) | Reconciler with replica leases instead of a central scheduler | Accepted |
| [0003](0003-pull-broker-abstraction.md) | Pull-based broker abstraction: subjects × consumer groups | Accepted |
| [0004](0004-runtime-protocol.md) | Agents via an HTTP runtime protocol with a callback gateway | Accepted |
| [0005](0005-default-deny-tool-gateway.md) | Default-deny capability grants enforced in a gateway | Accepted |
| [0006](0006-sqlite-default-postgres-production.md) | SQLite by default, PostgreSQL in production | Accepted |
| [0007](0007-nats-jetstream-default.md) | NATS JetStream as the default broker | Accepted |
| [0008](0008-offline-mock-provider.md) | Deterministic mock provider as the default model | Accepted |
| [0009](0009-dedicated-sandbox-daemon.md) | A Docker daemon dedicated to agent sandboxes | Accepted |
| [0010](0010-local-first-delivery.md) | Local-first delivery and external qualification | Accepted |
| [0011](0011-execution-boundaries.md) | Explicit native and sandbox execution boundaries | Accepted |
| [0012](0012-installation-identity.md) | Separate installation identity from integration credentials | Accepted |
| [0013](0013-contextual-chat-action-pills.md) | Compose a chat request with contextual action pills | Accepted |
| [0014](0014-eino-agent-runtime.md) | Use Eino for native turns and ship Go workflow agents | Accepted |
| [0015](0015-eino-console-chat-turns.md) | Use Eino to orchestrate model-assisted turns in Console Chat | Accepted |
| [0016](0016-no-coding-agent-clis-as-model-providers.md) | Do not use coding-agent CLIs as model providers | Accepted |

Format: context, decision, consequences, alternatives considered. New ADRs
take the next number with status *Proposed* in the pull request that
implements them.
