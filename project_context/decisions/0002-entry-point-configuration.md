# 0002. Resolve application settings at the command entry point

**Accepted · 2026-12-03**

Resolve external settings once at the Go command entry point and pass the parsed values or configured dependencies to the consumers. This catches configuration errors before serving and lets tests call the handlers without setting process environment variables.

The scaffold reads optional `NOTES_ADDR` in `main`, defaults to a loopback address and attempts the bind before announcing service readiness. Postman uses its own `baseUrl` to reach that listener. Keep the configuration inventory and boundary checks with external settings as they change. When a runtime secret is introduced, inject it at the same entry point through the service's configuration contract.

[Command entry point](../../cmd/notes/main.go) · [Configuration standard](../../standards/engineering/design-and-configuration.md) · [Configuration inventory](../../project_plan/local-development.md#local-configuration-inventory)
