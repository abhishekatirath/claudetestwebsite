# Working on Engineering Quest

## Branches
- `main` is always working and deployable.
- Work on short branches named `day-NN-short-topic` (e.g. `day-05-health-check`) or `fix/...`.
- Merge to `main` through a pull request after checks pass.

## Commits
Use clear messages in the form `area: what changed`, for example
`backend: add health-check endpoint` or `docs: day 2 user journeys`.

## Rules
- Never commit `.env`, passwords, keys or database dumps.
- Every change to the database goes through a migration in `backend/db/migrations`.
- Keep `PROJECT_PROGRESS.md` updated at the end of each development day.
- Technical content (lessons, questions) needs expert review before publishing.
