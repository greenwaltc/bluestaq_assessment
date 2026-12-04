# 0005. Use a persistent local CA and per-process demo signing key

**Accepted · 2026-12-03**

The assessment needs HTTPS and repeatable persona authentication. Generate a local CA and matching server certificate during startup. Bind to loopback so the local issuer can serve known fixture identities. Retain the certificate material with the SQLite data directory so a normal restart preserves client trust. Document how to add the public CA in the client with certificate verification enabled.

Use a process-local random JWT signing key. Restarting requires new demo tokens. SQLite remains the source of permissions and membership. Revisit the issuer and trust model for a deployment outside the local assessment. [Local settings](../../project_plan/local-development.md) · [OpenAPI contract](../../openapi.yaml)
