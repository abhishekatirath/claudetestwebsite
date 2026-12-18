# Frontend (React + TypeScript + Vite + Tailwind)

The Engineering Quest web app.

## Layout

| Folder | What goes there |
|---|---|
| `src/app/` | App-wide providers (data fetching, later the login session) |
| `src/routes/` | The list of pages and their URLs |
| `src/features/<feature>/` | One folder per screen group (marketing, system, auth, learn, …) |
| `src/components/` | Shared UI pieces (buttons, pills, cards) |
| `src/lib/api/` | Typed API client and data hooks |
| `src/styles/` | Tailwind entry and design tokens |
| `src/test/` | Test setup and helpers |

Libraries: React 19, React Router 7, TanStack Query 5, Tailwind CSS 4, Vite, Vitest + Testing Library.

## Run it

1. Start the database and API (see `../backend/README.md`).
2. In this folder, the first time: `npm install`
3. `npm run dev` and open http://localhost:5173, then **Check system status**.

The dev server forwards `/api/...` to the Go API on `API_PORT` from the
root `.env`, so there is no CORS setup in development. Set `VITE_API_BASE_URL=/api/v1`
in `.env`.

## Checks

```
npm run lint
npm run typecheck
npm test
npm run build
```

GitHub Actions runs all four on every change to `frontend/`.
