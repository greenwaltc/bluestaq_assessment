# Verification and historical checkpoints

Use the [current handoff](STATUS.md) for priorities. Read this page when a change depends on prior verification. Record the revision, the host and commands that matter to the result, and any gaps in coverage.

## Initial scaffold · 2026-12-03

The results below are from the initial repository setup through commit `cb3632f`.

| Check | Result |
|---|---|
| Cold start | On Apple Silicon macOS, a fresh clone with empty Mise and Go caches and no Mise, Task or Go on PATH launched with `./task dev:cold-start`. The default probe returned HTTP 200 with the expected JSON. Ctrl+C released port 8080. |
| Automated tests | All four Ginkgo/Gomega specs passed through `./task dev:test` in that clone. The working tree stayed clean. |
| Startup failure | An invalid listen address produced one structured failure event and a nonzero exit. |
| Postman | Newman ran the collection against the default service address. All three assertions passed. |

The lockfile also contains artifacts for Intel macOS and Linux x86-64 and ARM64. Execution on those hosts is unverified.

## Documentation migration · 2026-12-03

Verified the documented workflow in the assessment checkout at `a52815f` on Apple Silicon macOS with installed Mise tools. `./task --list` showed the documented workflows. All four specs passed through `./task dev:test`, and `./bin/mise exec -- go vet ./...` passed.

With `NOTES_ADDR=127.0.0.1:0 ./task dev:cold-start`, the service reported its selected loopback port. The health request returned HTTP 200 and all three Newman assertions passed with the Postman `baseUrl` set to that port. Ctrl+C released the listener. An invalid address through `./task dev:run` exited with a single `service.listen.failed` event.

## API contract and implementation baseline · 2026-12-03

At `7891db4`, the v1 OpenAPI 3.1.1 document passed openapi-spec-validator. Its method/path set matched all 12 PRD operations. Local references and examples resolved, and Postman’s OpenAPI converter produced a collection containing all 12 requests. These are document and import checks. Live v1 scenarios are tracked in the [implementation guide](../project_plan/implementation-guide.md).

On the Apple Silicon macOS assessment checkout, `./task --list`, `./task dev:test` and `./bin/mise exec -- go vet ./...` passed against the health scaffold.

## v1 API acceptance · 2026-12-03

Verified the runtime through `fd541d9` on Apple Silicon macOS from a fresh clone with an empty Mise state and Go caches and no Mise, Task or Go on PATH. One `./task dev:cold-start` installed the pinned tools, built the service and prepared the development CA and SQLite seed. A trusted health request passed. A separate warm test rejected an unrelated CA. Ctrl+C released the HTTPS listener after each run.

Newman ran the checked-in collection twice on the fresh API with CA verification enabled. Each run executed 72 requests and 177 passing assertions. The prepare folder then passed 20 assertions. After stopping and restarting on the same data directory, the verify folder passed 25 assertions with fresh tokens. The CA was unchanged, the retained note and grants survived, Bob’s removed membership stayed removed through the restart and the deleted note remained absent. Cleanup left zero notes and grants and restored the seven seeded memberships. The Go suite and vet passed.

The final OpenAPI file passed validation. Swagger UI rendered the contract using a temporary local relay that verified the upstream TLS certificate. In the explorer, Alice created a note and granted Bob viewer access. Bob’s read returned viewer. The checked-in Postman collection was exercised through Newman, Postman’s collection runner.
