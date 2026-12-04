# Code design and application configuration

## Choose a unit of responsibility

Apply the single responsibility principle to decisions. A unit should have one reason to change. For example, a request shape belongs at the HTTP boundary, note validation belongs with the operation that enforces it, and storage encoding belongs at the persistence boundary. Keep steps together when they enforce a single invariant. In review, name the decision the changed unit owns and trace one failure across its boundary. [Component ownership](architecture.md)

| Design choice | Rule for Team Notes |
|---|---|
| Composition | Assemble behavior from collaborators with explicit inputs. Use a struct when related operations share dependencies or state. |
| Dependency injection | Create long-lived adapters at the command entry point. Pass them to consumers at construction and pass operation-specific inputs through function parameters. The owner closes connections, clients and files. Document any ownership transfer. |
| Abstraction | Describe the operations the consumer needs. A function can supply a clock. Use a small consumer-owned interface when several operations share a meaningful contract or when a concrete dependency needs substitution. |
| Construction | Use ordinary initialization for straightforward values. Use a named constructor or factory when creation validates inputs, selects an implementation or acquires a resource. Make ownership and failure behavior explicit. |
| Encapsulation | Keep mutable state with the unit that enforces its invariants. Expose operations and values that preserve those invariants. |
| State lifetime | Keep request state with the request. Keep process-wide resources at the entry point or with the collaborator that owns them. Propagate request cancellation to work that should stop with the request. |

Review substitutions with the same observable examples. As storage is introduced, exercise a fake and the deployed adapter against the contract the consumer needs, including absence and failure as distinct outcomes.

### Choose a pattern for a concrete need

| Pattern | Prefer it when |
|---|---|
| Adapter | An external interface or representation differs from what the consumer needs. Translate at the boundary and preserve ordering, empty results and errors. |
| Decorator | A cross-cutting behavior wraps an operation through the same interface. Order HTTP middleware explicitly when that order affects results or failures. |
| Repository | Domain code needs stable data access while storage can evolve independently. Define operations in terms of the consumer's needs and domain values. |
| Strategy | A policy varies independently of callers. Pass it as a function or small interface and check each implementation against the same contract. |

## Name things for the work they do

Choose names that tell a reader what an object represents or what an operation does at its point of use. Apply this to packages, types, interfaces, files, functions, fields, parameters, constants and local variables.

- Use domain names consistently. A note ID and a team ID represent different values even when they share a storage type. Include units in raw numeric fields such as `duration_ms`. A Go `time.Duration` already carries its type.
- Name routines for their action. Prefer a verb such as `updateNote` when the name needs to distinguish it from other operations.
- Make names agree across declarations, call sites, tests and docs. Preserve published route, JSON and environment-variable names unless the change intentionally revises their contract.

## Decide where a value belongs

| Value | Owner |
|---|---|
| Listen address and future operator-supplied settings | Component entry point and its documented environment contract. |
| HTTP methods, paths and JSON fields | The handler, its tests and the published interaction examples. |
| Expected results in regression tests | The test fixture. Literal expectations keep a changed implementation from silently redefining the contract. |
| Go and Task versions | Mise manifest and its artifact lockfile. |

## Load, validate and operate configuration

1. Document a setting's owner, source, default or required status, valid values and when the component reads it. Update the local inventory when a developer must provide or rotate a value. [Local configuration inventory](../../project_plan/local-development.md#local-configuration-inventory)
2. Read external strings at startup. Parse and validate settings at the entry point and pass typed values inward where needed. Fail before serving if a required setting is invalid. The current entry point reads `NOTES_ADDR` and lets the TCP listener validate it.
3. Give each secret one configuration boundary at the component that consumes it. When credentials enter the stack, document the local input and keep it out of Git, command arguments, logs, error responses and committed Postman values. A hosted runtime can inject the same setting from its secret store.
4. Verify defaults and overrides through the normal entry point. Exercise missing or invalid input where applicable and confirm the failure leaves existing data intact when the change involves persistent state.
