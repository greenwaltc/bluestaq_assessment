# Team Notes project plan

Team Notes is a REST service for notes shared among team members. The Go scaffold currently supports local startup and a JSON health probe. The product direction is note CRUD and team sharing. API details, data storage and access rules belong to the milestones that introduce them.

| Area | Start here |
|---|---|
| Service entry point and ownership | [Architecture](../standards/engineering/architecture.md) |
| Developer commands and settings | [Local development](local-development.md) |
| Observable behavior and verification | [Acceptance](acceptance.md) |
| Current implementation, outstanding work and evidence | [Current handoff](../project_context/STATUS.md) |
| Durable technical choices | [Decision records](../project_context/decisions/README.md) |

When extending the API, update the relevant plan, Go contract tests and Postman examples together. Record an ADR when the change sets a durable API, storage, access or operational decision.
