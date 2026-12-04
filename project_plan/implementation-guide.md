# Implement Team Notes v1

**Implementer:** GPT-6.2 Sol · Extra High reasoning effort. **Starting point:** the Go scaffold and the v1 OpenAPI contract at commit `7891db4`. All seven implementation checkpoints are complete. Their handoffs record the verification evidence.

Start in the assessment checkout. Run `git rev-parse --show-toplevel`, `git status -sb` and `git log -5 --oneline`. Check that the tree contains the root PRD, OpenAPI file and Task launcher. Read the agent instructions, the active checkpoint and the sections of the contract that it owns. The PRD defines product behavior. OpenAPI defines the wire contract. This guide sequences delivery. Resolve a discrepancy against those sources before changing a public promise. [Agent instructions](../AGENTS.md) · [PRD](../PRD.md) · [OpenAPI](../openapi.yaml)

At the starting revision, `./task --list`, `./task dev:test` and `./bin/mise exec -- go vet ./...` passed on Apple Silicon macOS. At that revision the Postman collection exercised HTTP health only. The handoffs below record the later HTTPS, authorization and persistence checks.

## Stop and resume

1. Find the first checkpoint whose **State** is `active` or `blocked`. If none is open, take the first `pending` checkpoint whose dependency is done. Read its embedded handoff and inspect the actual diff and relevant commits. Preserve user edits.
2. Set that checkpoint to `active`. Work in the independently verifiable slices listed there. Tick a slice when its observable behavior works. Use the existing Task entry points and add the Ginkgo/Gomega cases and ordered Postman interactions as each public behavior becomes runnable. Commit each smallest working step with its tests and docs.
3. Update the checkpoint **in place** after each slice and before a handoff. Record which slice works, paths and commit or diff, the command and observed outcome, and the next concrete action. Keep tokens, keys and note contents out of evidence. Keep the project handoff current at milestones. [Current handoff](../project_context/STATUS.md)
4. If interrupted mid-change, preserve the working tree. Record uncommitted paths and the failing or unrun check. Distinguish observed results from intended ones. Use `blocked` for an unresolved dependency and name what would unblock it. When resuming, verify the prerequisite and the last relevant check. Use `git show` for a recorded revision or `git diff` for unfinished work.
5. Set `done` only after the checkpoint’s exit evidence exists. Include the handoff with the change where possible. A commit subject and affected paths suffice to find a commit that contains its own checkpoint entry. At a clean checkpoint boundary record the next checkpoint. Each new session should be able to continue using this file and Git alone.

### Example of a mid-checkpoint restart

Suppose checkpoint 5 has a committed grant-list handler and an unfinished grant update. Its handoff should identify the list-handler commit, the files changed since then, the last test run and the first unverified case (for example, reducing a grant after leaving its team). On restart, check the commit and diff, run that case, then finish the update slice. Marking the entire sharing checkpoint done would hide the unfinished write path.

## Delivery sequence

| Checkpoint | Depends on | Public contract or outcome |
|---|---|---|
| 1. Local HTTPS | Scaffold | `getHealth` over trusted local TLS |
| 2. Durable roster | 1 | Stable SQLite state, migrations and seed fixtures |
| 3. Demo identities | 2 | `issueDevToken` and a reusable authenticated request boundary |
| 4. Private notes | 3 | `createNote`, `listNotes`, `getNote`, `replaceNote`, `deleteNote` |
| 5. Explicit sharing | 4 | `listGrants`, `setGrant`, `revokeGrant` and effective roles |
| 6. Mutable membership | 5 | `addMember`, `removeMember` and immediate access changes |
| 7. Evaluator walkthrough | 6 | Clean startup, ordered Postman run, restart, cleanup and evidence |

**Contract review gates.** Compare each changed operation to its `operationId` in [openapi.yaml](../openapi.yaml). Check security, parameter names, input constraints, media types, success and denial responses, and examples. Import the single-file contract using your OpenAPI explorer or Postman. The import describes the API; maintain executable assertions in the checked-in collection. If editing the contract, rerun an OpenAPI 3.1 validator and repeat the import before recording evidence.

For changes to Go behavior, run `./task dev:test` and target the changed entry point. Use `./bin/mise exec -- go vet ./...` for affected Go work. Keep unit coverage for role calculation and validation, real SQLite and HTTP/TLS integration coverage for boundaries, and regression coverage for observed failures and the PRD edge cases. Use disposable local data and ephemeral ports for automated tests. [Engineering standards](../standards/engineering/implementation.md) · [Testing](../standards/quality/testing.md)

### 1. Local HTTPS

**Start from** the existing `cmd/notes` listener, `GET /healthz`, four bootstrap specs, root Taskfile and HTTP Postman smoke request. Read the local development inventory before introducing settings.

- [x] Preserve `./task dev:cold-start` and `./task dev:run`. Prepare reusable local TLS material and serve the existing health response over HTTPS. Establish a local CA with a server certificate valid for `127.0.0.1`. The contract uses port 8080 and the public trust file `.local/team-notes/tls/ca.pem`. Generate material locally, ignore generated files, restrict private-key access and preserve trust across normal restarts.
- [x] Keep the assessment issuer’s future transport boundary in mind. Use a loopback listener for a stack exposing the local issuer. Validate address and TLS configuration before advertising readiness. Preserve a useful structured startup failure with safe fields.
- [x] Change the Postman base URL and health request instructions with the transport change. Document how a developer imports the public CA, the address override and the startup/shutdown workflow. Preserve JSON status, media type and body.

**Exit evidence.** Launch via Task, then run `curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz`. Record a successful trusted connection, rejection with an unrelated CA, restart using the original CA, and a released port after Ctrl+C. Run the smoke collection with certificate verification enabled.

**Handoff 1**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Go TLS startup, Postman health and CA setup in README |
| Last verification command and result | Task startup, curl trust, unrelated CA rejection, unchanged CA after restart, port release and Newman smoke passed. |
| Outstanding failure or unrun check | — |
| Next action | Initialize persistent SQLite and seed the fixed roster. |

### 2. Durable roster

**Start from** checkpoint 1 and the storage ADR. Add persistence before exposing operations that depend on it. [Storage decision](../project_context/decisions/0004-sqlite-and-note-authorization.md)

- [x] Choose and pin a SQLite driver compatible with the repository’s Go toolchain and target hosts. Prefer a driver that preserves the one-task bootstrap without a host compiler prerequisite. Document the choice and run `go mod tidy` through Mise. Initialize one shared `*sql.DB` at the entry point. Give tests an isolated temporary data directory.
- [x] Add versioned, transactional initialization. Persist users, teams, memberships with fixed admin status, notes with immutable owner, and explicit grants with role constraints. Enforce unique user/team memberships and one grant per note and recipient of a given kind. Separate user and team grant tables are one straightforward way to enforce foreign keys for both recipient types. Apply foreign key enforcement on every SQLite connection. Couple note deletion to grant deletion.
- [x] Seed once. On an empty database create alice, bob, casey and devon. Alice and Bob are ordinary members of blue and red. Casey is the fixed admin of blue, red and green. Devon has no memberships. Store stable IDs. A normal restart must preserve removed edges, even if they appeared in the initial seed. Keep the data file outside build output. Document its location and configuration.

**Exit evidence.** With an actual temporary SQLite file, open an empty store, verify the seed, modify an ordinary membership in the fixture, close and reopen it twice, and confirm the change persists. Exercise referential integrity and migration rollback on failure. Run the normal service with the same initialization path. Record the driver, migration version and operating system tested.

**Handoff 2**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Versioned SQLite schema and seeded memberships in cmd/notes/database.go. Uses modernc.org/sqlite v1.38.2 without a C compiler. |
| Last verification command and result | Apple Silicon macOS: database reopen, FK checks and rollback tests passed. The TLS/Postman smoke passed with the startup database path. |
| Outstanding failure or unrun check | — |
| Next action | Wire the local issuer and protected request boundary. |

### 3. Demo identities

**Start from** the seeded store, trusted listener, and `TokenRequest`, `Token`, `BearerAuth` and error components in OpenAPI.

- [x] Implement the shared JSON response and request behavior at the HTTP boundary. For JSON writes require the advertised media type, one object, supported fields and non-null values of the specified types. Keep authentication and resource-level checks ahead of validation that might disclose a note or recipient. Emit the documented JSON error for application failures. A 204 has an empty body.
- [x] Implement local `POST /dev/tokens` for seeded identities. Use a maintained JWT library, an explicitly selected signing algorithm and locally protected signing material. Set subject, issuer, audience and short expiry. Validate signature, allowed algorithm, temporal claims, issuer, audience and known subject on protected requests. Construct shared standard-library pointers such as the logger and database handle at the entry point. Model application-specific behavioral dependencies with consumer-owned interfaces. Keep caller identity scoped to the request. A token never supplies note privileges.
- [x] Add public health and token requests to the Postman flow and capture tokens in run-local variables. Use synthetic fixtures or a controlled clock for expiration tests. Keep credentials out of exports and logs. [Logging standard](../standards/quality/logging.md)

**Exit evidence.** Over trusted TLS, issue a token for Alice, prove that the authentication boundary resolves Alice, and check unknown persona and bad input responses. Test that a protected test handler rejects missing, expired, invalidly signed, wrong-issuer and wrong-audience tokens with the contract’s 401 and bearer challenge. Reuse that middleware on the real note routes in checkpoint 4.

**Handoff 3**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Integrated the local JWT issuer and reusable authenticated request boundary. |
| Last verification command and result | JWT tests and trusted HTTPS Postman token issuance passed. Denials cover missing tokens, unknown subjects, wrong signature, issuer and audience, and expiry. |
| Outstanding failure or unrun check | — |
| Next action | Register authenticated private note CRUD. |

### 4. Private notes

**Start from** the authentication boundary and SQLite store. Apply note visibility to each read and write. With an empty grant set only the owner can access a note. Use the same ownership decision where checkpoint 5 extends it to collaborators.

- [x] Deliver create, detail and list. Source ownership from the authenticated caller, generate stable opaque IDs and return the contract’s JSON representation. A title must contain a non-whitespace character. On create, an omitted body becomes an empty string. Return a JSON array for the caller’s list, including `[]` for zero visible rows.
- [x] Deliver replacement and deletion. PUT requires both title and body. Reject attempts to set server-owned fields. Replace both values atomically on an existing authorized row. Test that the last authorized commit wins, including a stale title. A later PUT cannot recreate a deleted note.
- [x] Keep authorization and the write in one consistent database operation or transaction. Return identical 404 status and JSON for hidden and missing notes. Extend the Postman collection with Alice’s CRUD requests, Bob’s private-note denial and note IDs captured from create.

**Exit evidence.** Run Go and HTTP tests for title-only creation, whitespace-only titles, empty and omitted replacement bodies, owner-field injection, stale full replacements and permanent deletion. Interleave Alice and Bob requests against one server and inspect lists as well as detail responses. Verify a failed write leaves both fields unchanged and an owner’s note survives reopening SQLite.

**Handoff 4**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Authenticated private create, list, read, full PUT and permanent DELETE. |
| Last verification command and result | Go CRUD regressions and trusted HTTPS Postman CRUD flow passed. |
| Outstanding failure or unrun check | — |
| Next action | Implement owner-only grant operations and effective roles. |

### 5. Explicit sharing

**Start from** the PRD access matrix and the note, grant and role schemas. Add each sharing operation together with enforcement on existing CRUD routes.

- [x] Derive effective access for a given note and caller from owner, explicit user grant and all grants to current teams. Owner takes precedence; otherwise editor outranks viewer. With no path to access, omit the row from a list and conceal it on resource requests. Make list and detail agree. Aggregate or use existence checks so duplicate grant paths yield one note. Return only the caller’s effective role.
- [x] Add owner-only grant list, upsert and removal. Validate recipient kind and existence after checking note visibility and owner privilege. A visible collaborator gets 403 on owner operations. A signed-in outsider always gets the canonical 404 for that note. Verify this order even with invalid role input or an unknown recipient.
- [x] Compare a requested team grant with its existing value inside the same write transaction. A current team member who owns the note may set either grant. After leaving, the owner may list, retain, reduce or remove the existing grant. Creating or increasing it requires rejoining. For a direct grant, any known user is eligible. Enforce these rules at the moment of mutation and retest overlapping access after each removal.
- [x] Add Postman examples for owner-only grant visibility, the direct viewer plus team editor case, idempotent grant updates and surviving direct access. Delete the scenario note at the end so repeat runs start clean.

**Exit evidence.** Use real SQLite rows to cover direct, team, overlapping team and owner access. Test a grant to Devon outside Alice’s teams and denial of a new grant to green. Use fixture membership changes for the departed-owner cases until checkpoint 6 exposes the real roster API. Confirm editors can replace content but cannot delete or delegate. Verify deleting a shared note removes all grant rows in the same commit. Exercise the owner’s team-grant transition table in one focused suite:

| Owner belongs to recipient team? | Existing team grant | Requested change | Expected |
|---|---|---|---|
| Yes | Any | Create, set either role, or remove | 204 |
| No | Absent | Create viewer or editor | 403 |
| No | Viewer | Retain viewer / elevate to editor | 204 / 403 |
| No | Editor | Retain editor / reduce to viewer | 204 / 204 |
| No | Any | Remove for known team | 204 |

**Handoff 5**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Effective roles and owner-only grant list, upsert and removal. |
| Last verification command and result | Go sharing tests and trusted HTTPS Postman grant scenarios passed. SQLite integration tests cover an owner departing a recipient team and cascading note deletion. |
| Outstanding failure or unrun check | — |
| Next action | Expose admin-only membership and verify same-token changes through HTTPS. |

### 6. Mutable membership

**Start from** the fixed-admin seed and both membership operations. The membership tests should use the same valid token before and after membership changes so the evidence demonstrates live permission evaluation.

- [x] Require an admin of the addressed team to add or remove existing ordinary users. Protect fixed admins, including against self-removal. A repeated add preserves the existing role; a repeated removal of an absent ordinary member succeeds. Perform the admin check before looking up the target user. Keep role data outside membership requests.
- [x] Exercise the real roster routes against the sharing policy. As Casey, remove Bob from an editor team. With the same Bob token immediately check the lower effective role, list visibility, read, and 403 on replacement. Add Bob back and verify the next request regains team access.
- [x] Remove Alice from a team to which she has granted editor, then add a new ordinary member to that team. Verify the newcomer receives editor access. As Alice, retain the grant, reduce it to viewer, try to elevate it, revoke it and try to recreate it. Confirm both increases are denied while absent. Rejoin and recreate successfully.
- [x] Include interleaved and concurrent access checks with separate authenticated users. Verify a write begun after a committed revocation cannot succeed using stale authority. Confirm no partial content or grant updates and no privilege leakage after request reuse.

**Exit evidence.** Cover non-admin requests, admin self-removal, another team’s privileges, unknown targets, repeated writes and a team admin acting on a note. Use a test fixture with separate team admins to exercise cross-team denial. Demonstrate the owner-departure and same-token downgrade over real HTTPS in Postman. Restore only the ordinary memberships changed by the scenario.

**Handoff 6**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | Admin-only roster operations with fixed admins and same-token role changes. |
| Last verification command and result | Go tests and trusted HTTPS Postman run passed for overlapping roles, owner departure, fixed admin denial and post-revocation writes. |
| Outstanding failure or unrun check | — |
| Next action | Add restart fixtures, verify a fresh clone and update project handoff. |

### 7. Evaluator walkthrough and restart

**Start from** the implemented operations, the PRD acceptance table and the evolving Postman collection. Use a disposable data directory for destructive and restart scenarios. Preserve a developer’s existing notes and membership changes.

1. From a fresh checkout on the host under test, exercise the one-task cold start with empty project tool caches and no preinstalled Mise, Task or Go on PATH. Import the CA, use the contract’s server URL and run health and token requests.
2. Run an ordered collection scenario. Alice creates a private note; Bob’s initial read returns 404. Alice gives Bob direct viewer, blue viewer and red editor. Verify Bob sees one note, edits it, and cannot enumerate grants. Casey removes Bob from red. Retain Bob’s token, assert viewer and 403 on edit. Remove the blue grant, verify his direct read survives, then revoke his direct grant. Assert list omission and identical private/missing 404s.
3. Run the departed-owner and permanent deletion cases from checkpoints 5–6. Make the restart interaction explicit in the collection: prepare a retained note with changed grants, delete a second one, and remove an ordinary membership. Save only the required fixture identifiers locally across runs. Stop the task, restart against the same file, obtain fresh tokens as necessary and run the verification folder. Assert retained content and effective roles, preserved grants and membership changes, and absence of the deleted note.
4. Clean up scenario-owned notes and restore fixture memberships to their observed starting state. Make the run repeatable with the documented initial roster. Start roster-changing demonstrations against a fresh disposable directory with the documented seed. Keep IDs and the last successful mutation in local runner state so a restart can continue verification or cleanup. Keep real data intact and provide recovery steps for an interrupted Postman run.
5. Import the versioned OpenAPI file into a GUI explorer with local request capability. Follow its authentication instructions and execute representative owner and collaborator requests. Verify examples, serialized fields, MIME types, authorization, status codes and empty 204 bodies against the running service. A converter pass alone checks import compatibility; record live explorer and collection results separately.
6. Run the Go suite and vet through Mise. Record the host, revision, commands, results, untested platforms and any remaining limitations in the handoff and evidence history. Update the README and acceptance guide to match the verified entry points and TLS trust steps. [Acceptance](../PRD.md#acceptance-and-evaluation) · [Evidence history](../project_context/EVIDENCE.md)

**Exit evidence.** All PRD acceptance rows have a reproducible passing check. Record the Postman run totals, the intermediate downgrade and denial results, the restart observations and the final clean shutdown. Confirm tests and smoke runs can be repeated after cleanup.

**Handoff 7**

| Update before stopping | Current value |
|---|---|
| State | done |
| Completed slices and revision or uncommitted paths | All v1 operations and repeatable collection at fd541d9. The ordered fixture includes optional Prepare and Verify restart folders. |
| Last verification command and result | Fresh macOS ARM64 clone launched without Mise, Task or Go on PATH. Two Newman runs passed 72 requests and 177 assertions each. Across a real restart, Prepare passed 20 assertions and Verify passed 25. Go tests, vet and live owner/viewer Swagger UI checks passed. |
| Outstanding failure or unrun check | — |
| Next action | Implementation complete. Use the verification history when reviewing or extending v1. |
