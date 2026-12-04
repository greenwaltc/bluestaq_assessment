# Local development workflows

Use the project-pinned Go and Task toolchain. The root `./task` launcher uses the bundled Mise bootstrap, so a checkout can run Task before the developer has installed it. Run automated tests with disposable fixtures. [Local development guide](../../project_plan/local-development.md) · [Bootstrap decision](../../project_context/decisions/0001-local-development.md)

## Maintain composed workflows

Trace callers when changing a Taskfile recipe, prerequisite, shared script or resource lifetime. Put the most composed workflows first. Keep ordered steps in a parent's `cmds` list when later steps need earlier outputs. Update a shared recipe at its owner so its callers use the same implementation.

Cold start owns first-run tool installation and calls the same foreground launch task used for repeat runs. Verification runs explicitly. Keep the owning docs and recipes together and remove obsolete steps when the workflow changes. When adding process or storage dependencies, document who owns shutdown and what data a normal stop retains.

Check a fresh setup when startup changes, a populated setup when an upgrade changes, and shutdown or cleanup when resource lifetimes change. Use the same commands and lockfiles in local development and any future CI workflow. [Taskfile](../../Taskfile.yml) · [Acceptance checks](../../project_plan/acceptance.md#first-run-acceptance)

## Update the toolchain

Edit the pin in `mise.toml`, regenerate artifacts with `./bin/mise lock`, and review the version, platform URLs and checksums together. Keep the lockfile with the manifest change. For a Mise bootstrap upgrade, regenerate the pinned script with `mise generate install-script --localize --version VERSION --write bin/mise` using the version selected for the project. Review `min_version` in the manifest alongside that script.

Exercise the documented task with the new lockfile. For a startup change, include an isolated checkout with an empty tool cache and no global Go, Task or Mise on its PATH. Record the tested host separately from other locked platforms. [Manifest](../../mise.toml) · [Artifact lockfile](../../mise.lock)
