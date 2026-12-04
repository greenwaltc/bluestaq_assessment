# Team Notes

Team Notes is a local HTTPS REST API for writing private, plain-text notes and sharing them with people or teams. A note starts visible only to its owner. The owner can grant **viewer** or **editor** access, change who has access, and permanently delete the note. When someone has access through several teams or a direct grant, their strongest current role applies.

For example, Alice can give Bob permission to read a release checklist and give his team permission to edit it. When Bob leaves that team, he can still read the checklist through Alice’s direct grant. His next edit is denied, even with the token he used to edit a moment earlier. This take-home project makes that behavior easy to inspect: one Go service, a persistent SQLite database, and a Postman collection that runs the scenario from both users’ perspectives.

## 2-3 Design Choices, and What I would have done given more time.

- Sharing: The highest direct or team grant wins so overlapping memberships behave predictably and a user keeps any access granted independently.
- Ownership: One user owns each note, and team admins manage membership. I wanted clear accountability for sharing and deletion while keeping team administration simple.
- Cold start: One command bootstraps and runs the API so a new developer or evaluator can test it from a fresh clone without manual tool setup. Plus one cold start command really helps me with how smooth of a brain I have.

Given more time, I would have production-hardened the API, built a working CI/CD pipeline, and set up automated cloud infrastructure provisioning--all testable locally with Colima (I'm on a Mac) and Kind (kubernetes-in-docker).

## Quickstart

### Developer tools

Start in the folder you just cloned, where you can see `Taskfile.yml` and the executable `task`. Use a terminal on macOS or Linux (including Linux under WSL) on x86-64 or ARM64. The launcher uses Bash, standard shell utilities, tar, curl or wget, and shasum or sha256sum. The first run needs internet access to download tools and Go modules. The repository launcher supplies Mise, Task, and Go. SQLite runs inside the service.

### Start the service

In your first terminal, run:

```sh
./task dev:cold-start
```

The first launch downloads the pinned toolchain, builds the service, creates a local development certificate, and seeds the database with demo users and teams. Wait for the JSON log event `service.listening`. **Leave this terminal running** while you send requests from another terminal or Postman.

### Check the connection

Open a second terminal in the same repository folder and run:

```sh
curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz
```

Expect `{"status":"ok"}`. The `--cacert` argument tells curl to trust the public certificate authority generated on your machine. If port 8080 is occupied, launch with `NOTES_ADDR=127.0.0.1:8081 ./task dev:cold-start` and use port 8081 in both curl and Postman.

### Try it in Postman

1. Open the Postman desktop app. Under **Settings → Certificates → CA Certificates**, add `.local/team-notes/tls/ca.pem` from the checkout. Keep SSL certificate verification enabled.
2. Choose **Import** and select the [Team Notes collection](postman/team-notes.postman_collection.json). Its `baseUrl` defaults to `https://127.0.0.1:8080`. Change it if you chose another port.
3. On a freshly seeded database, select **Run collection** and run the requests in order. **01 · Start here** obtains short-lived demo tokens. **02 · Notes and sharing** creates a note and exercises access as Alice, Bob, team admin Casey, and outsider Devon. Follow the test results: several requests deliberately expect a denial, and a passing assertion means the API enforced it.

The API binds to loopback. Its local issuer lets you act as a seeded persona for the assessment. Press **Ctrl+C** in the first terminal to stop the service. Use `./task dev:run` to start it again. Notes, grants, memberships, and certificate material persist in `.local/team-notes/`. Tokens must be obtained again after restart; the collection handles this.

### Browse the HTTP API reference

```sh
./task dev:api-docs
```

This builds [the OpenAPI contract](openapi.yaml) into a browser reference with separate index sections for HTTP endpoints, data schemas, and standard error responses. You can browse it with the service stopped. If your environment has no browser launcher, open `.local/openapi/index.html` manually.

### Browse the Go code reference

Run this from the repository root to build the reference and open it in your default browser.

```sh
./task dev:docs
```

Use the declaration index to explore the Go implementation, including handlers, types, and helpers. The task uses the pinned Go toolchain and runs independently of the API. On macOS it uses `open`. On Linux it uses `xdg-open`. If your environment has no browser launcher, open the generated `.local/godoc/index.html` manually.

## Evaluator Review Guide

| Review question | How to evaluate it |
|---|---|
| Does the API deliver the promised behavior? | Compare the [PRD permission matrix](PRD.md#access-rules) with the [OpenAPI contract](openapi.yaml). Trace one create, edit, and delete from the [route registrations](cmd/notes/main.go) to the [note handlers](cmd/notes/notes.go). Check that full replacements require both fields and deletion belongs to the owner. |
| Does authorization hold when membership changes? | In Postman folder 02, watch Bob edit through the red team, lose editor access, and receive `403` on his next edit with the same token. After his last grant is revoked, his list omits the note and his read returns the same `404` as a missing ID. Inspect how [note access](cmd/notes/notes.go), [grants](cmd/notes/sharing.go), and [membership changes](cmd/notes/members.go) produce those outcomes. |
| Does state really survive a restart? | Run **03 · Prepare restart fixture** separately with **Keep variable values** enabled. Stop the server, run `./task dev:run` with the same data directory, then run **04 · Verify restart and clean up**. It checks the retained note, its grants, Bob’s reduced role, and the deleted note. A whole-collection run executes these folders back-to-back; the manual stop exercises persistence. |
| Are the tradeoffs appropriate for this scope? | Run `./task dev:test` for the Ginkgo/Gomega suite and `./bin/mise exec -- go vet ./...` for static checks. Compare the [SQLite transaction setup](cmd/notes/database.go) with the [storage decision](project_context/decisions/0004-sqlite-and-note-authorization.md). Consider what serializing writes buys for permission consistency and what it costs under load. |

For a separate assessment run, start with a new directory, for example `NOTES_DATA_DIR=.local/reviewer ./task dev:cold-start`. Trust the CA under that directory’s `tls/ca.pem`, and use the same `NOTES_DATA_DIR` when restarting. This gives the collection its expected initial roster and keeps its membership changes separate from your own notes.
