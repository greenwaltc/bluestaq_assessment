# Implementation and code review

## Code and dependencies

- Write the normal path in execution order. Validate untyped input at the boundary, use typed values internally and handle expected failures where recovery is possible. Preserve diagnostic context when translating dependency errors and emit one actionable failure at the owning boundary.
- Prefer explicit parameters and return values. Limit mutable state to its owner, keep resource lifetimes visible and separate computation from network, database and filesystem effects.
- Prefer Go's standard library for service code. Add a module for a concrete capability and review maintenance, license, platform support and transitive cost. Keep `go.mod` and `go.sum` together when changing module dependencies. Resolve changes with the Mise-pinned toolchain using `./bin/mise exec -- go mod tidy`.
- Format affected Go files with `gofmt`. Keep lockfile regeneration reproducible through the owning tool and avoid mixing unrelated formatting with behavior changes. [Toolchain updates](../platform/local-development.md#update-the-toolchain)

## Code comments

- Document Go interfaces and functions where callers need to know a precondition, side effect, failure mode or resource lifetime. Use Go doc comments for exported declarations.
- Place an inline comment beside the choice it explains. Describe why the choice matters, such as why a retry must reuse the same operation ID. In tests, explain deliberately incomplete data or synchronization that makes a failure reproducible.
- Let names, types and assertions describe ordinary operations. Keep setup in the owning development guide and durable rationale in the decision record. Review comments with the code they describe.

## Change and review

1. Describe one observable outcome and its owner. Commit the smallest change that works by itself. Include changes to contract examples, tests, developer workflows and migrations when the outcome depends on them.
2. Identify affected callers and existing stored data. For writes, consider retry, concurrency and partial failure. For a fix, capture the failure at the lowest layer that reproduces it.
3. Run formatting, relevant static checks and the affected specs. Exercise changed boundaries through the public entry point. Choose evidence that demonstrates the actual outcome, such as an HTTP response, a Postman run or a before-and-after data check. [Acceptance checks](../../project_plan/acceptance.md)
4. Review ownership, compatibility, error paths and recovery. For changes involving team access or shared data, check which actors can act on each relevant resource. Resolve public contract differences in the examples and tests before committing.
