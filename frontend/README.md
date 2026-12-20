# Frontend (React 19 + Vite)

See the root [README](../README.md) for setup and [AGENTS.md](../AGENTS.md) for the rules.

- `src/services` own all HTTP (`authFetch` keeps the access token in memory and renews it via the refresh cookie).
- `src/hooks` own state, `src/components` render.
- `src/types` alias the generated `src/types/api.gen.ts` (`npm run api:types` after a backend API change; never edit it by hand).

```bash
npm run dev      # :5173, proxies /api to :3000
npm run lint && npm test && npm run build
```
