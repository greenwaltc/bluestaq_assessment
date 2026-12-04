# 0003. Use structured service events in both development modes

**Accepted · 2026-12-03**

Prototype and Production use the same service event format so a developer can diagnose the same outcome locally or in a future telemetry backend. Configure Go's JSON `slog` handler at the command entry point. Keep its native time, level and message fields and give service events stable `event_name` values. Record successful listening only after the socket binds and emit a single error at the boundary that handles a terminal failure.

Use the foreground console during local development. Choose a collector and map the established fields when hosted export is needed. A collector can change without revising the Go producer contract.

[Agent settings](../../AGENTS.md#agent-settings) · [Structured logging standard](../../standards/quality/logging.md) · [Command entry point](../../cmd/notes/main.go)
