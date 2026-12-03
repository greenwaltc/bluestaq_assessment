# Team Notes

## Developer tools

From the checkout, run `./task tools:install` to install the project's locked tools. The launcher downloads Mise, and Mise provides Task and Go. Downloads are cached under `.mise/`. Run `./task --list` to list the workflows.

Use macOS or Linux on x86-64 or ARM64, including Linux under WSL. The launcher uses Bash, standard shell utilities, tar, curl or wget, and shasum or sha256sum. First-time tool installation and Go module downloads need network access.

[Contributor guide](AGENTS.md) · [Current handoff](project_context/STATUS.md)
