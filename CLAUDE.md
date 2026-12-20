# CLAUDE.md

@AGENTS.md

## Claude Code notes

- Project skills live in `.claude/skills/` and load on their own; for backend
  endpoint or schema work, follow `add-api-endpoint` step by step.
- Before claiming a change works, run the package's checks (see Commands) and
  report the exact commands and results; say what you could not verify.
- Ask before anything destructive or hard to undo (dropping data, rewriting
  migrations, force-pushing, deleting files you didn't create).
