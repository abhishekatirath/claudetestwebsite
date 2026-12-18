# 09 · Deployment, backups and operations (Days 57–58, 85)

Status: **files ready and tested locally; no server exists yet.** Choosing a host,
buying a domain and creating accounts needs Abhishek (see "Needs a person" below).

## What runs in production

| Container | Image | Purpose |
|---|---|---|
| `web` | `frontend/Dockerfile` (nginx) | Serves the built React app; forwards `/api/` to `api`; security headers; long cache for hashed `/assets/`. |
| `api` | `backend/Dockerfile` (distroless, non-root) | Go API on port 8080. Also contains `/app/migrate` and `/app/admin`. |
| `migrate` | same image | One-off: applies database migrations (`--profile tools`). |
| `db` | `postgres:16-alpine` | Database in a named volume. A managed PostgreSQL can replace it later. |

Files: `deploy/docker-compose.prod.yml`, `deploy/nginx.conf`, `deploy/security-headers.inc`,
`deploy/env.prod.example`, `scripts/backup-db.sh`, `scripts/restore-db.sh`.

Checked on Dec 18 2026: both images build; migrations 1–10 apply; `/api/v1/health`
answers through nginx; page routes such as `/app/world` return the app; headers present;
a backup dump restores cleanly.

## First deployment (staging)

1. A Linux server with Docker (2 vCPU / 4 GB RAM is enough for the pilot; see the hosting plan).
2. `git clone https://github.com/abhishekatirath/claudetestwebsite /srv/engineering-quest`
3. `cp deploy/env.prod.example deploy/.env.prod` and fill in long random values
   (`openssl rand -base64 48`). Never commit this file.
4. `docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env.prod up -d --build`
5. `docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env.prod --profile tools run --rm migrate`
6. Put HTTPS in front of port 8000: Caddy (`reverse_proxy localhost:8000`), the host's
   load balancer or Cloudflare. The API refuses insecure cookies in production, so HTTPS is required.
7. Make the first admin: register in the browser, then
   `docker compose ... exec api /app/admin grant-role you@example.com admin`.
8. Grant Abhilasha `reviewer` the same way after they register.

Updating: `git pull`, then steps 4 and 5 again. Migrations only move forward in production;
`migrate down` is for development.

## Backups (Day 85)

- `scripts/backup-db.sh` — daily custom-format `pg_dump`, keeps 14 days. Add to cron.
- Copy dumps off the server every day (object storage such as Cloudflare R2 / S3).
  A backup on the same disk is lost with the server.
- `scripts/restore-db.sh <file>` — stops the API, restores, starts it. Asks you to type RESTORE.
- **Practise a restore on staging once a month.** An untested backup is not a backup.
- Retention: study-helper logs are deleted after 90 days
  (`/app/admin purge-tutor-logs 90`, weekly cron). Everything else stays while the account exists.

## Monitoring (minimum)

- Uptime check on `https://<domain>/api/v1/health` every minute (UptimeRobot or the host's own).
- `docker compose logs api` — JSON logs with request ids; errors at level ERROR.
- Disk space alert at 80 % (database volume and backups).

## Infrastructure review (Day 85)

| Risk | Current answer | Later |
|---|---|---|
| Server lost | Daily off-site dump; rebuild from git in under an hour | Managed PostgreSQL with point-in-time recovery |
| Secret leaked | Secrets only in `.env.prod` on the server; rotate `JWT_SECRET` (logs everyone out) | Secret manager |
| Traffic spike | One API container is plenty for hundreds of students | Add replicas behind the proxy; the API is stateless |
| Suspended user keeps access | Refresh tokens are revoked at once; access tokens live up to 15 min | Shorter access tokens or a deny-list if needed |
| Big 3D download on phones | World code (≈245 kB gzipped) loads only when the world is opened; list view as fallback | Compress models when real art arrives |

## Needs a person

- Pick a host and create the account (billing is in Abhishek's name).
- Buy a domain and point DNS at the server.
- Off-site backup bucket and its keys (put them on the server only).
- Decide the support email address shown in the privacy policy.
