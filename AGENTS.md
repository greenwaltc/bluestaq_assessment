# Team Notes agent instructions

## Agent settings

```yaml
development_mode: Prototype
verification_scope: Targeted
review_detail: Brief
```

Edit these values to change the project defaults. An explicit request can override a setting for one task.

### Development mode

- **Prototype** (default). Implement only what the requested behavior needs to work. Keep the path from entry point to result easy to trace. Include the checks and failure handling needed for correctness. Defer speculative abstractions, optional features and hardening for hypothetical workloads.
- **Production**. Design the feature for deployment and ongoing operation. Harden an affected path when a concrete risk warrants it, such as lost updates on concurrent writes or an unsafe data migration. Explain the risk and verify the fix.

In both modes, build required infrastructure from reproducible definitions with environment-specific configuration, least-privilege access and externally supplied secrets. Keep the local workflow runnable through the same application configuration boundary. Deployment requires authorization for the target environment. Apply the structured logging standard to runtime changes in both modes. [Local workflow standard](standards/platform/local-development.md) · [Structured logging](standards/quality/logging.md)

### Verification scope

- **Targeted** (default). Run the checks required by the affected standards and verify the changed behavior through its normal entry point. For a prose edit, check claims against the owning code, decision, or evidence and verify links.
- **Full**. Also run the full local test suite and any affected workflows it omits. Report checks that could not run. [Acceptance checks](project_plan/acceptance.md)

### Review detail

- **Brief** (default). Summarize the outcome, verification and any unresolved limits.
- **Walkthrough**. Also trace the changed path in execution order with file references.

## Find the owning code or document

Start with the row that fits the request. Check the working tree before editing. Search for the relevant heading, symbol, or task and read the surrounding section. Reuse context already verified in this session while its sources remain current.

| Request | Start with | Expand when |
|---|---|---|
| Question or documentation edit | The source that owns the claim | The answer depends on a decision, previous verification or live behavior. |
| Component change | Affected Go package, nearest tests and applicable standard | A caller, API contract or stored data is affected. Check the boundary and its tests. |
| Shared contract or workflow change | The route or Taskfile recipe, its callers, and the relevant plan or decision | Follow it through the Go entry point, Task composition or Postman runner as applicable. |
| Resuming or handing off work | [Current handoff](project_context/STATUS.md) and the working tree | Confirm the recorded claims against code or historical evidence before relying on them. |

Once you know the owner, affected callers, and how to verify the outcome, proceed. Follow another link when it resolves a specific uncertainty. [Project map](project_plan/README.md) · [Standards](standards/README.md) · [Decision records](project_context/decisions/README.md)

## Keep the repository current

- Treat every document as living. Update the owning README when contributor commands or expectations change. Update plans, contract examples and standards when their promises change. Record a durable design choice in an ADR and link superseded and successor records in both directions.
- Update the handoff when a milestone, blocker or verification result changes what the next contributor needs to know. Preserve historical verification with its revision. Keep routine work in Git and credentials outside the repository. [Project context](project_context/README.md)
- Trace composed tasks when a change affects commands, prerequisites, shared scripts or resource lifetimes. Update the owning Taskfile recipe and its docs together. Verify the affected entry points, including shutdown when resource lifetimes change. [Composed workflows](standards/platform/local-development.md#maintain-composed-workflows)
- Review names along changed code paths. When an integration changes a developer-supplied setting, record its owner, source and entry point in the local configuration inventory. [Naming](standards/engineering/design-and-configuration.md#name-things-for-the-work-they-do) · [Configuration inventory](project_plan/local-development.md#local-configuration-inventory)
- Commit each smallest independently working development step, with code, tests and docs needed for that step. [Change and review](standards/engineering/implementation.md#change-and-review)
- Keep each user prompt and its user-facing replies in the AI-assisted development record, with the active model and reasoning level. Record unavailable metadata explicitly. Preserve previous entries and append corrections. [AI-assisted development record](AI_ASSISTED_DEV_RECORD.md)

## Adjust investigation depth

- **Clear request, direct evidence and limited impact.** Start with the closest authoritative source and run a targeted check through the normal entry point.
- **Unexpected failure, conflicting evidence or consequential uncertainty.** Identify the plausible explanations and inspect the smallest check that distinguishes them. Expand when the result warrants it.
- **Shared interfaces, team access, stored notes or hard-to-reverse changes.** Trace affected callers, failure modes and recovery. Verify consequential behavior through the public boundary.
- **Uncertainty resolved.** Return to the direct path. Read or rerun a check when the result could change the next action or conclusion.

## Waiting for builds and jobs

- Wait with a bounded timeout when the result gates the current task. Inspect the exit status and relevant output before acting.
- For a routine status request, check once unless the state conflicts with earlier evidence. For a long job requested to run independently, confirm it started and give its status command and remaining verification.
- When asked to monitor through completion, use bounded waits or sparse status checks. Report meaningful changes and verify the requested outcome before ending the turn.
