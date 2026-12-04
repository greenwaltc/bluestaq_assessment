# Local development

## Toolchain and prerequisites

Use the root launcher on a supported shell host. It downloads a pinned Mise binary if needed. Mise selects the Task tool from the lockfile, and the Taskfile installs or uses the pinned Go version. The launcher stores its tool state and downloads in `.mise/`. See the quick start for host prerequisites and the bootstrap workflow standard for updating pins. [Quick start](../README.md#developer-tools) · [Toolchain updates](../standards/platform/local-development.md#update-the-toolchain)

## Local development workflows

| Workflow | Entry point | Result |
|---|---|---|
| First launch | `./task dev:cold-start` | Runs `tools:install` first, then delegates to `dev:run`. |
| Repeat launch | `./task dev:run` | Runs `go run ./cmd/notes` through Mise and keeps the service in the foreground. |
| HTTP API reference | `./task dev:api-docs` | Builds `.local/openapi/index.html` from the OpenAPI contract and opens it in the default browser. |
| Go code reference | `./task dev:docs` | Builds `.local/godoc/index.html` from the Go doc comments and opens it in the default browser. |
| Automated checks | `./task dev:test` | Runs the Go suite with fresh test execution through the pinned toolchain. |
| Inspect the running service | Postman **Run collection** | Runs the HTTPS health, identity, note, sharing, membership and restart fixtures on the seeded roster. |
| Stop the local service | Ctrl+C in its terminal | Stops the foreground task and releases its listener. Tool downloads, SQLite state and TLS material persist. |

Wait for `service.listening` before sending requests. For a startup failure, read the `service.listen.failed` event and check the address syntax and port availability. [Taskfile](../Taskfile.yml) · [Logging](../standards/quality/logging.md) · [Postman collection](../postman/team-notes.postman_collection.json)

## Local configuration inventory

| Needed for | Setting and source | Where it is read | Default and when to change it |
|---|---|---|---|
| Local HTTPS listener | `NOTES_ADDR`. Choose a free port on `127.0.0.1`, `localhost` or `::1`. | Shell environment inherited by `cmd/notes`. | `127.0.0.1:8080` when unset or empty. Set the override before starting the task and restart to apply a change. |
| Postman requests | `baseUrl`. Use the URL that matches the local listener. | Collection variable in Postman. | `https://127.0.0.1:8080`. Update the value before the next run when using a different listener. |
| Local data and development certificates | `NOTES_DATA_DIR`. Choose a writable directory. | Go startup. | `.local/team-notes`. SQLite uses `notes.sqlite` and the public trust certificate is in `tls/ca.pem`. Restart with the same directory to reuse trust. |

When adding a credential, record how to obtain its development value and which component consumes it. Keep the actual value outside version control. [Configuration standard](../standards/engineering/design-and-configuration.md#load-validate-and-operate-configuration)

## Isolated fixture runs

Use a fresh data directory when running roster fixtures independently of your working database. Start with `NOTES_DATA_DIR=.local/assessment-run ./task dev:cold-start` and add that directory’s `tls/ca.pem` to the client. Use the same directory for both halves of a restart check. The issuer generates a new signing key on each launch, so the verify folder requests new tokens. If a collection run stops mid-fixture, start the next isolated run with a fresh directory. The original directory remains available for inspection.
