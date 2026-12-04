# Development standards

These standards adapt Discoveri's implementation, testing, structured logging and composed-workflow guidance to this Go service.

- Prefer Go's standard library for runtime behavior. Name functions and settings for their responsibility. Resolve host-specific settings at the entry point and document defaults alongside the run command.
- Use Ginkgo and Gomega with Go's test runner. Exercise logic directly, check HTTP behavior across a real listener, and keep regression examples for contracts and fixed defects. Keep tests independent of a developer's running service.
- Emit structured JSON service events to stdout. Include severity, event name and a readable message. Record startup after binding succeeds and failures at the boundary that handles them. Keep note content, credentials and request bodies out of logs.
- Put workflows with the most composed tasks first in the Taskfile. Express ordered steps in the task's command list. Pin developer tools with Mise. Verify startup changes from an empty checkout tool cache and check shutdown when a task owns a process.
- Maintain Postman requests in execution order. Give each request an action-oriented name, a working default address and assertions a developer can interpret in the runner.
