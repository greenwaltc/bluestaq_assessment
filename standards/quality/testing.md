# Testing and regression coverage

Use Ginkgo and Gomega with Go's test runner through `./task dev:test`. Keep setup local to the specs that use it, use synthetic notes and team identifiers, and release files, connections and servers with the owning spec's cleanup. Exercise composed launcher commands when they change. [Acceptance checks](../../project_plan/acceptance.md)

| Check | What it establishes | Current example |
|---|---|---|
| Unit | Exercise validation or a handler directly with controllable inputs. Assert observable output and errors. | A recorder checks status, content type and body for the health handler. |
| Integration | Exercise the boundary with real transport or the selected storage adapter. Let the runner choose an available port for disposable servers. | `httptest.NewServer` verifies the Go mux over a loopback HTTP connection. |
| Regression | Keep a concise example of a bug or a client-visible contract edge. Reproduce a fix at the lowest layer that exposes it. | An unknown path returns 404 and POST to the health route returns 405. |

When adding stateful features, cover successful writes, validation and relevant retry or concurrent updates. When changing a data format or migration, test a fresh store and a disposable copy containing records written by the previous version. Verify the invariant and compare affected records before and after. For team access changes, exercise permitted and denied requests with distinct fixtures.

## Maintain the Postman collection

Keep the collection runnable from an import with a working local address, ordered request names and instructions where the developer starts. Assert the status and the response fields that demonstrate the interaction. Update the collection with changed API behavior and run it against the service started through the normal task.

When a sequence creates resources, capture identifiers from the creating response and use those values in later requests. Include a cleanup interaction when the scenario owns resources that should be removed. Make the setup and expected outputs clear from within the collection. Keep committed variable values local and free of credentials. [Team Notes collection](../../postman/team-notes.postman_collection.json) · [Postman quick start](../../README.md#try-it-in-postman)
