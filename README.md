# Team Notes

The [Product Requirements Definition](PRD.md) describes the v1 service. Import the [OpenAPI contract](openapi.yaml) to explore the planned API. The [implementation guide](project_plan/implementation-guide.md) tracks delivery. The commands below run the current scaffold.

## Start the service

From the repository root, run one task.

```sh
./task dev:cold-start
```

Wait for the `service.listening` event, then open `https://127.0.0.1:8080/healthz`. For a trusted request, use `curl --cacert .local/team-notes/tls/ca.pem https://127.0.0.1:8080/healthz`. Expect HTTP 200 and `{"status":"ok"}`. Stop the foreground process with Ctrl+C. Use `./task dev:run` for later starts.

To use a different address, run `NOTES_ADDR=127.0.0.1:8081 ./task dev:cold-start`. The service reads this optional host:port setting at startup and defaults to `127.0.0.1:8080`.

Run `./task dev:test` to execute the Ginkgo/Gomega specs.

## Try it in Postman

After startup, add `.local/team-notes/tls/ca.pem` under Postman **Settings → Certificates → CA Certificates** with SSL verification enabled. Import [the Team Notes collection](postman/team-notes.postman_collection.json) into Postman and select **Run collection** while the server is running. The collection includes its local URL, request order and expected results. For a custom port, change its `baseUrl` variable.

## Developer tools

From the checkout, run `./task tools:install` to install the project's locked tools. The launcher downloads Mise, and Mise provides Task and Go. Downloads are cached under `.mise/`. Run `./task --list` to list the workflows.

Use macOS or Linux on x86-64 or ARM64, including Linux under WSL. The launcher uses Bash, standard shell utilities, tar, curl or wget, and shasum or sha256sum. First-time tool installation and Go module downloads need network access.

[Contributor guide](AGENTS.md) · [Local workflows](project_plan/local-development.md) · [Current handoff](project_context/STATUS.md)
