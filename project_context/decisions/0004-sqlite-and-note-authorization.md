# 0004. Persist note sharing in SQLite and resolve access per request

**Accepted · 2026-12-03**

The assessment runs a single Go service on a developer machine. Use a persistent SQLite database so notes, grants and roster changes survive restarts while the cold start can run without provisioning a database server.

Use the subject of a validated JWT to identify the caller. Resolve access from the note owner, explicit grants and current team memberships. This makes a revocation effective on the next request even while the caller’s token is valid. Every note operation, including listing notes, must enforce that rule. The API owns authorization and must keep each decision consistent with the data read or written.

Revisit storage if the deployment needs multiple hosts sharing the database or substantially greater write concurrency. Revisit the authorization boundary if database-enforced per-user policies become a requirement. [Product requirements](../../PRD.md#access-rules) · [Acceptance scenarios](../../PRD.md#acceptance-and-evaluation)
