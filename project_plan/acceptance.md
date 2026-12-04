# Acceptance

Verify the 12 HTTPS operations against the [OpenAPI contract](../openapi.yaml) and the [PRD acceptance scenarios](../PRD.md#acceptance-and-evaluation). Use a disposable seeded data directory so the fixture can change membership and permanently delete the notes it creates.

## First-run acceptance

1. From a fresh clone with empty tool and Go caches, run `./task dev:cold-start`.
2. Wait for `service.listening` and configure your client to trust the public CA. Run the [Postman collection](../postman/team-notes.postman_collection.json) in folder order. It issues tokens, enforces sharing and deletes the scenario notes.
3. For a real restart check, run **03 · Prepare restart fixture** with Postman’s **Keep variable values** enabled. Press Ctrl+C, start again using the same data directory and run **04 · Verify restart and clean up**. The fixture identifiers must remain available to the second folder. Verify retained data and access, missing deleted content and restored fixture membership after cleanup.
4. Run `./task dev:test` and `./bin/mise exec -- go vet ./...`. Verify that Ctrl+C releases the listener. Record the verified host and results. [Verification history](../project_context/EVIDENCE.md)
