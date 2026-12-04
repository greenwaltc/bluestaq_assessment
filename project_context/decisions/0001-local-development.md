# 0001. Bootstrap a Go service through Mise and Task

**Accepted · 2026-12-03**

The first milestone must run a Go main function on a fresh developer machine. A bare Taskfile requires an installed task runner, so ship a repository launcher that obtains a pinned Mise and runs the pinned Task. Task owns the ordered tool installation and service launch. The first run requires network access and subsequent runs reuse local downloads.

Use the Go standard library for the service. Expose a loopback health check as the Postman smoke interaction. Keep note routes, persistence and team access decisions for their own milestones. Use Ginkgo and Gomega to verify the Go behavior.

Revisit the bootstrap when supporting a host outside the documented shell and toolchain platforms. Update the contributor commands and lockfile together with any change to the install path.

## Workflow and lifecycle

Keep composed Taskfile tasks at the top and express dependent children in execution order. `dev:cold-start` runs `tools:install` and then calls `dev:run`. The same run task owns later foreground starts. Verification is an explicit `dev:test` workflow. Stop the foreground task with Ctrl+C and reuse the tool cache on the next run.

Review shared child tasks and their callers together. When a new resource changes startup, shutdown or retention, update the associated workflow and exercise it using disposable state.

[Local guide](../../project_plan/local-development.md) · [Taskfile](../../Taskfile.yml) · [Mise manifest](../../mise.toml) · [Artifact lockfile](../../mise.lock) · [Workflow standard](../../standards/platform/local-development.md)
