# Source

Vendored, unmodified, from [supabase/agent-skills](https://github.com/supabase/agent-skills)
(`skills/supabase-postgres-best-practices`), commit `c9be0e931b7930f7d02126d04774d904c381e7d7` (2026-10-02).
License: MIT (Supabase). ~2.9k GitHub stars when vendored.

This project talks to Postgres only through Prisma and its migrations, and
authorizes in the NestJS layer: Supabase-specific rules (RLS policies, `auth.uid()`,
PostgREST, Supabase CLI) do not apply. Project rules in `/AGENTS.md` win on any conflict.

Update: copy the folder again from a newer commit and change the hash above.
