# Acceptance

The setup milestone has one public interaction. `GET /healthz` returns HTTP 200, content type `application/json` and the JSON object `{"status":"ok"}`. The Go regression specs also cover an unknown subpath and an unsupported method. [Handler](../cmd/notes/main.go) · [Specs](../cmd/notes/main_test.go)

## First-run acceptance

1. In a fresh checkout with empty project tool caches and no Mise, Task or Go on PATH, run `./task dev:cold-start` from the repository root.
2. Wait for the JSON event `service.listening`. Send the health request at the reported address. For the default address, run the imported Postman collection with its bundled `baseUrl`.
3. Press Ctrl+C and confirm the listener releases its port. Run `./task dev:test` and verify all specs pass.

Verify an address override or invalid setting through the same Taskfile path when startup or configuration changes. An invalid address should exit with a structured `service.listen.failed` event. [Configuration inventory](local-development.md#local-configuration-inventory) · [Verification history](../project_context/EVIDENCE.md)

## Checks as behavior grows

Verify changed Go packages with the affected Ginkgo specs and exercise changed public paths against the running service. Add client-visible assertions to the Postman sequence when it gains new interactions. When storage or team access changes, include the applicable populated-data or access-boundary checks from the testing standard. [Testing standard](../standards/quality/testing.md)
