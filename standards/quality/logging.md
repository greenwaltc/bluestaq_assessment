# Structured logging

Use structured events in both development modes. Configure the service logger at the command entry point. The Go service writes one JSON object per event to stdout using `slog`. Local development can inspect the console directly. [Logging decision](../../project_context/decisions/0003-structured-logging.md) · [Go entry point](../../cmd/notes/main.go)

## Record format

Keep each event name, attribute type and unit stable so saved queries and diagnostics can rely on them. Team Notes uses the Go JSON handler's field names.

| Field | Presence | Meaning |
|---|---|---|
| `time` | Always | Timestamp with time zone offset as formatted by Go's JSON handler. |
| `level` | Always | Uppercase logging level. |
| `event_name` | Always for application events | Stable, dot-separated identifier, such as `service.listening` or `service.listen.failed`. |
| `msg` | Always | Short human-readable description. |
| Event-specific fields | As needed | Explicitly selected context, such as the bound `address` on startup. Include units in raw numeric fields and use bounded categories for outcomes or errors. |

```json
{"time":"2026-12-03T23:54:08Z","level":"INFO","msg":"Listening for HTTP requests","event_name":"service.listening","address":"127.0.0.1:8080"}
```

## Events and severity

Use `INFO` for meaningful expected transitions, such as a successful bind. Use `WARN` when an operation recovers or continues with reduced functionality. Use `ERROR` when an operation fails. Record a terminal failure once at the boundary that knows its final outcome. The current service uses the Go handler's default `INFO` threshold. Use `DEBUG` for temporary diagnostics when a component exposes a supported level setting.

## Privacy and future export

Select fields explicitly. Exclude note titles and bodies, raw request and response payloads, credentials, cookies, connection strings and personal identifiers. Dependency errors and stack traces can contain the same data. Log safe categories and sanitize diagnostic detail before emitting it. Apply these rules to local diagnostics as well as hosted logs.

If export is needed, keep the destination mapping at the collector and keep delivery off the request path. Bound any buffer a collector or adapter owns. When metrics are introduced, use bounded labels such as operation and outcome for request counts and latency. Keep identifiers and free text out of labels.

## Verify a logging change

Exercise the changed boundary locally with one normal outcome and one representative failure. Inspect the emitted JSON for parseability, the expected fields and level, and one terminal failure event. When inputs could contain sensitive data, use a recognizable dummy value and confirm it stays out of the output.
