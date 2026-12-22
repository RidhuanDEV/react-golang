# CLAUDE.md

@AGENTS.md

## Claude Code notes

- Project skills live in `.claude/skills/` and load on their own; for backend
  endpoint or schema work, follow `add-api-endpoint` step by step.
- Test backend changes with `curl` against the dev server on localhost (see
  Testing in AGENTS.md). Do not write unit or e2e test files for the backend:
  this saves tokens. Start the server in the background once and reuse it.
- Every API change creates or updates its API docs in the same change: edge
  cases and error statuses in the OpenAPI description, then the regenerated
  `openapi.json` and `api.gen.ts`. Test from those docs, reading one endpoint
  with `jq` instead of the whole spec.
- Before claiming a change works, run the package's checks (see Commands) and
  report the commands, the API calls with their status codes, and what you
  could not verify.
- Ask before anything destructive or hard to undo (dropping data, rewriting
  migrations, force-pushing, deleting files you didn't create).
