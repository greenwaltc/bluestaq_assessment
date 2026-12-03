# Team Notes agent instructions

Use Discoveri's Prototype, Targeted and Brief defaults here. Implement the requested behavior, verify it through the normal developer entry point, and report the result and any limits. A user can request broader verification or a walkthrough.

Check Git status before editing. Start with the owner of the behavior and its closest tests. When a command or contract changes, trace its callers, including Taskfile composition and Postman requests. Keep checks proportional to the change. Commit each smallest independently working step with a message describing its outcome.

| When changing | Read and maintain |
|---|---|
| Developer commands or local configuration | The root README and owning task or entry point |
| Code, tests or operational events | [Development standards](standards/README.md) |
| A durable technology or interface decision | [Decision records](project_context/decisions/README.md) |
| A milestone, blocker or verification result | [Current handoff](project_context/STATUS.md) |
| AI-assisted development | [Development record](AI_ASSISTED_DEV_RECORD.md) |

Treat every document as living. Update the owning document in the same step as a changed promise. Preserve historical prompts, responses and accepted decisions. Append corrections or link a superseding decision when history needs clarification. Keep prompt entries paired with their responses, model and reasoning setting. Record unavailable metadata explicitly. Keep credentials out of the repository.
