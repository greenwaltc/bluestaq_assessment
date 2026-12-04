# Team Notes development standards

Use the table to find the standard for the boundary you are changing. Consult the project plan when a change depends on intended behavior and the handoff when it depends on implementation status.

| If you are changing | Read |
|---|---|
| Package boundaries, HTTP contracts, or data ownership | [Architecture and decomposition](engineering/architecture.md) |
| Code structure, dependency injection, names, or settings | [Code design and application configuration](engineering/design-and-configuration.md) |
| Go code, comments, dependencies, or review workflow | [Implementation and code review](engineering/implementation.md) |
| Taskfile, bootstrap scripts, lockfiles, or local resources | [Local development workflows](platform/local-development.md) |
| Ginkgo/Gomega specs, fixtures, or Postman collection runs | [Testing](quality/testing.md) |
| Log events, severity, fields, or privacy | [Structured logging](quality/logging.md) |

When a change revises agreed behavior, update the plans, contract examples, tests or standards that would otherwise describe the old behavior. Keep tool versions with the manifests and experimental measurements with the evidence. [Project map](../project_plan/README.md) · [Current handoff](../project_context/STATUS.md) · [Decision records](../project_context/decisions/README.md)

The baseline adapts the engineering, local workflow, testing and logging guides in Discoveri at revision `55aa05986c206b3f666c41fbbc3d94a75e966166`. The Team Notes guides are the working source for this repository.
