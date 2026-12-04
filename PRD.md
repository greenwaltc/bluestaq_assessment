# Team Notes REST API — Product Requirements Definition

**v1 assessment scope · 2026-12-03**

Team Notes lets a person write a private note, share it with named people or teams, and withdraw access later. The owner controls who can read and edit each note. A teammate can use one list to find everything they can currently read.

This document defines the target product. The current scaffold runs a Go service with a health probe. The evaluator’s path through the finished product is to start the stack with one task, import the Postman collection, and run a sharing scenario across several identities. For current implementation and verified platforms, see the [handoff](project_context/STATUS.md).

## User journeys

- **As a note owner**, Alice creates a note with a title and plain-text body. It starts private, even among her teammates. She can give Bob direct viewer access and give Team Blue editor access. She can see and change both grants.
- **As a collaborator**, Bob sees the note once even when he has several sources of access. His note response tells him which role he currently has. If he loses his last editor grant, his next edit is denied, even with the token he used for a successful edit moments earlier.
- **As a team admin**, Casey can add or remove an existing user as an ordinary member of Blue. The roster change affects access to every note shared with Blue. Administering Blue conveys only Blue’s granted role on a particular note.
- **As an evaluator**, a developer can follow these interactions in order in Postman, inspect the same contract in an OpenAPI explorer, restart the stack, and verify the resulting state.

## Scope and data

| Concept | v1 rules |
|---|---|
| User | A seeded identity with a stable ID. A user can own many notes and belong to several teams. |
| Team | A seeded group with a stable ID and at least one seeded admin. Admins belong to their teams. Users, teams and admin assignments are fixed for the assessment. |
| Membership | The relationship between one user and one team. Only that team’s admins can add or remove ordinary members. Admins cannot be removed, including by themselves, or promoted or demoted through the API. |
| Note | Has a stable ID, exactly one owning user, a title with visible text and a plain-text body that may be empty. The authenticated creator becomes the owner. Ownership lasts for the life of the note. |
| Grant | One explicit role, viewer or editor, for one user or one team on one note. A note can have several user and team grants. Each note–recipient pair has at most one explicit grant. |

**Scope boundaries.** Team-owned notes, ownership transfers, account and team provisioning, admin-role changes, individual exceptions that override a stronger team grant, full OAuth, live updates over WebSockets, edit merging, conflict resolution and recovery of deleted notes are outside v1.

## Access rules

For every request to note data, identify the caller from their validated token. The owner has the owner role. For anyone else, take the highest of the caller’s direct grant and the grants attached to all teams the caller **currently** belongs to. Editor outranks viewer. An empty set of applicable grants yields no access. Evaluate this rule in the API against persisted state, for both individual resources and collection queries. A successful request by one caller must never expose data to the next caller.

| Action on a particular note | Owner | Editor | Viewer | Signed-in user without access |
|---|---|---|---|---|
| See in own list | Once | Once | Once | Omitted |
| Read content and own effective role | Yes | Yes | Yes | 404 |
| Replace title and body | Yes | Yes | 403 | 404 |
| Inspect explicit grants or change sharing | Yes, under the rules below | 403 | 403 | 404 |
| Delete permanently | Yes | 403 | 403 | 404 |

Any authenticated seeded user may create a private note. Return an empty list for a user with no visible notes. Reading a private note by guessed ID must have the same status and error body as reading a missing note. Rejected requests must leave content, membership and grants intact.

### Changing access

- **Direct grant.** An owner can share with any known user, including someone outside all of the owner’s teams. A direct grant survives departure from a team and removal of that team’s grant. Removing a direct grant affects only that source of access.
- **Team grant.** An owner can grant or increase a team’s access only while the owner belongs to that team. A team grant applies uniformly to its current members, including people who join later. A direct viewer grant cannot downgrade an editor grant inherited from a team.
- **Owner leaves a recipient team.** The note stays with its owner and the existing team grant survives. The owner can still inspect, reduce or revoke it. The owner must rejoin before elevating viewer to editor or recreating a revoked grant. Repeating an existing grant at the same role leaves it unchanged.
- **Revocation takes effect on the next request.** Recompute access from remaining sources after each committed grant or membership change. Team admins can change ordinary membership even if this indirectly gives a new member access to a shared note. They gain no authority over the note’s grant list.
- **Visibility of grants.** Only the owner can inspect the explicit recipients and roles. Collaborators receive their own effective role in list and detail responses. Keep other recipients, team membership and grant sources out of those responses.

## HTTP contract

POST creates a note, PUT fully replaces it and DELETE permanently removes it. The table gives the working contract for implementation. The development-token path, grant and membership path spellings, JSON field names and unspecified success codes are proposed wire conventions. The implementation’s OpenAPI document will own the exact schemas and examples. All routes use HTTPS. Note and team operations require a bearer token. Requests with payloads use JSON. Responses with bodies use JSON, including errors.

| Method and path | Who may call it | Success |
|---|---|---|
| `GET /healthz` | Local health client | 200 with `{"status":"ok"}`. |
| `POST /dev/tokens` | Local assessment client | 200 with a short-lived signed bearer token for the requested seeded persona. |
| `POST /notes` | Signed-in user | 201 with the new private note and its server-assigned ID. |
| `GET /notes` | Signed-in user | 200 with the caller’s visible notes, each once. |
| `GET /notes/{id}` | Owner, editor or viewer | 200 with the note and the caller’s effective role. |
| `PUT /notes/{id}` | Owner or editor | 200 with the updated note. Replaces both writable fields of an existing note. |
| `DELETE /notes/{id}` | Owner | 204 after permanently removing the note and all its grants together. |
| `GET /notes/{id}/grants` | Owner | 200 with explicit recipient types, IDs and granted roles. |
| `PUT /notes/{id}/grants/{type}/{recipientId}` | Owner | 204 after setting the role for that recipient. Apply the team eligibility rule above. |
| `DELETE /notes/{id}/grants/{type}/{recipientId}` | Owner | 204 after removing the explicit grant. Other sources of access survive. |
| `PUT /teams/{teamId}/members/{userId}` | Admin of that team | 204 after ensuring the existing user is a member. Repetition preserves their membership and existing role. |
| `DELETE /teams/{teamId}/members/{userId}` | Admin of that team | 204 after removing an ordinary membership. Reject attempts to remove a seeded admin. |

The seeded identities and team IDs must be discoverable in the local collection and explorer examples. This gives an evaluator usable recipients without requiring a global roster endpoint. Proposed recipient path values are `users` and `teams`. A grant update accepts `{"role":"viewer"}` or `{"role":"editor"}`. Repeating a grant update must produce a single grant. Adding ordinary membership takes no role input.

### Note representation and write behavior

For example, Bob sends a full replacement to `PUT /notes/{id}` while he holds an editor grant.

```json
{"title":"Release checklist","body":"Verify the sharing scenario in Postman."}
```

A successful response could be:

```json
{"id":"note-42","ownerId":"alice","title":"Release checklist","body":"Verify the sharing scenario in Postman.","effectiveRole":"editor"}
```

- **Create.** Require a string title with visible text. Permit title-only creation, storing an empty body. Accept an explicit empty body. Ownership comes exclusively from the authenticated identity.
- **Replace.** Require both title and body as strings, including an explicit empty string to clear the body. Reject invalid or missing fields before persisting changes. Only title and body are writable. A content update cannot change the owner, effective role or grants.
- **Concurrent writes.** The last authorized replacement committed wins in full. Bob’s stale copy may overwrite Alice’s more recent title. A later PUT cannot recreate a deleted note. All reads after successful deletion return 404 for that ID.
- **Validation and errors.** Use 400 for invalid JSON, invalid field types, a blank title or an unsupported grant role. Use 401 for absent or invalid authentication on protected routes. Use 403 when a caller with note visibility lacks the required privilege, including an owner attempting an ineligible team grant. Use the same 404 for missing and invisible notes. A 204 response has an empty body. Document safe, consistent JSON errors and include examples in OpenAPI.

## Identity, transport and implementation constraints

- **Local authentication.** Provide a lightweight, local-only token issuer that Postman can call for a documented seeded identity. Issue short-lived, signed JWTs. The API validates the signature, validity period, expected issuer and intended audience, then resolves the subject to a known user. Unknown personas cannot obtain tokens. JWTs establish identity. The database supplies current authorization. The demo requires neither a browser login nor an external identity provider.
- **HTTPS.** Run the local API and issuer over TLS. Make local development certificates usable by Postman with certificate verification enabled. The collection or its import instructions must identify the trust material and matching local hostname. Keep private keys and tokens out of version control and logs.
- **Persistence.** Use SQLite on persistent local storage outside temporary build output. Save notes, users, teams, ordinary memberships, fixed admins and explicit grants. Initialize the seed roster on first setup. Normal starts must preserve intentional changes, including removed memberships, revoked grants and deleted notes. Complete each state change atomically, including deletion of a note and its grants. Keep authorization checks consistent with the write they authorize.
- **Go.** Use the standard library’s HTTP server and structured JSON logging through `net/http` and `log/slog`. Construct shared standard-library dependencies such as `*sql.DB` and `*slog.Logger` at the entry point and inject their pointers. Use consumer-owned interfaces for application-specific behavioral dependencies. Concrete data models are appropriate at the JSON boundary. Keep tokens, keys and note contents out of diagnostics. [Development standards](standards/README.md)
- **Developer workflow.** Preserve the one-task cold start through `./task dev:cold-start`. Mise owns tool versions. Keep composed workflows first in the Taskfile and make repeat launches reuse persistent state. Maintain Ginkgo/Gomega coverage through `./task dev:test`. Update commands, configuration inventory, decisions, Postman examples and the living development record with each independently working implementation step. [Contributor instructions](AGENTS.md)

## Acceptance and evaluation

The following are completion criteria for v1. Use Ginkgo/Gomega for unit, integration and regression checks. Use the Postman collection to show observable behavior through the running HTTPS service.

| Scenario | Passing observation |
|---|---|
| First run and identity | From a fresh checkout, one Taskfile workflow starts the service and prepares usable local state. With local trust configured, Postman verifies TLS, checks health and obtains tokens for named personas. A protected request without a token, or with an expired or invalidly signed token, returns 401. |
| Private by default | Alice and Bob share a team. Alice creates a note. Only Alice sees it until she makes an explicit grant. Bob gets the same 404 for its ID and an unknown ID. |
| Overlapping grants | Alice gives Bob direct viewer, Blue viewer and Red editor. Bob belongs to both teams. His list contains the note once with editor access. His PUT succeeds. An ordinary unshared user still cannot see the note. |
| Least privilege with the same token | A Red admin removes ordinary member Bob. Bob’s next edit returns 403 and his read succeeds as viewer. Remove his remaining team source and confirm the independent direct grant still works. Alice then revokes the direct grant. With his original valid token Bob sees no entry and gets 404 by ID. |
| Distinct admin roles | A team admin with viewer access cannot update, delete or manage grants on Alice’s note. A collaborator cannot enumerate recipients. Alice’s note ownership alone cannot change the team roster. Admins may add and remove ordinary users of their own team. A non-admin cannot do so and even an admin cannot remove a seeded admin. |
| Sharing eligibility | Alice can grant a known user outside her teams direct access. Attempting a new grant to a team she has never joined fails. Repeating a permitted grant or changing it to another role leaves one explicit grant per recipient. |
| Owner leaves a team | Alice is an ordinary member of Blue and grants it editor. An admin removes Alice. Existing and newly added Blue members still benefit. Alice can reduce the grant to viewer. Her attempt to restore editor fails. She can revoke the grant. Recreating it fails before she rejoins and succeeds afterward. |
| Content, replacement and deletion | A title-only note can be created. A blank title or incomplete replacement fails without changing saved content. Two authorized full replacements issued from the same initial copy leave the last committed title and body. Only Alice can delete her note. Deletion returns 204 and subsequent accesses return 404, including by Alice. |
| Restart | Stop and restart the stack with the same data directory after creating a retained note, changing its grants, removing an ordinary member and deleting a second note. Verify content, effective access, explicit grants and memberships. The removed membership and deleted note stay absent. |
| Explorer and collection usability | Import the OpenAPI contract into an API GUI explorer. A new developer can identify how to authenticate, who may call each operation, and what a success or denial looks like. Import the Postman collection and run the numbered scenario with documented personas and local trust. It captures IDs and tokens, checks responses, and leaves shared fixtures usable for another run. |

Keep the OpenAPI descriptions readable without Go or SQL knowledge. Document methods and paths, request and response schemas, bearer authentication, local issuer setup, JSON examples and expected error statuses for each operation. Keep the collection’s order, variable names and assertions aligned with that contract. Update this PRD when an agreed product behavior changes. [Discussion and decisions](AI_ASSISTED_DEV_RECORD.md) · [Implementation status](project_context/STATUS.md)
