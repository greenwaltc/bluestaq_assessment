# Architecture and decomposition

Organize code around decisions that change independently. Today `cmd/notes` is the composition entry point. It reads the listen address, configures the logger, binds the listener and serves a standard-library mux. `routes()` owns the current HTTP interaction and gives tests the same handler as the running service. [Go entry point](../../cmd/notes/main.go) · [Project map](../../project_plan/README.md)

As note behavior grows, keep these responsibilities visible in the code.

| Boundary | Responsibility |
|---|---|
| Command entry point | Read and validate settings, assemble concrete dependencies and manage process-scoped resources. |
| HTTP handler | Parse and validate the request shape and translate typed results into documented status codes, headers and response bodies. |
| Note operations | Own note and team access rules when implemented. Keep a rule in one place when several routes rely on it. |
| Persistence | Own storage-specific queries, constraints and transaction lifetimes when a store is selected. Keep changes that enforce one invariant atomic. |

Introduce a package or interface when ownership, an external dependency or an independent lifecycle calls for it. A pure transformation can remain a directly callable function. When a public route changes, review its client-visible status, headers and JSON together with the Postman request and Go regression specs. When a data or access boundary changes, trace a representative failure to its public outcome. [Design and configuration](design-and-configuration.md) · [Testing](../quality/testing.md)
