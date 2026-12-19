# 16 · Release checklist (Day 89)

Status: **checklist and automated checks ready; not yet run on a real server** (no host yet).
Use it twice: once before the closed pilot (staging, invite-only) and once before public launch.

## 1. Automated checks

On the server, after deploying (docs/09 steps 4–5):

```sh
# Configuration and database (read-only):
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env.prod exec api /app/preflight
# The site from the outside:
sh scripts/smoke-test.sh https://<your-domain>
```

`preflight` prints PASS / WARN / FAIL and exits with 1 on any FAIL. It checks:

| Check | FAIL when | WARN when |
|---|---|---|
| configuration | any setting is invalid (secret too short, bad durations, insecure cookies in production) | |
| APP_ENV | not `production` or `staging` | `staging` |
| JWT_SECRET | still the example value | |
| CORS_ALLOWED_ORIGINS | empty, not https, a placeholder or local address | |
| REGISTRATION_MODE | | `invite` (right for the pilot, switch to `open` at launch) |
| migrations | any not applied | |
| demo content | any `[DEMO]` lesson, question, card or interview question | |
| admin account | no active admin | |
| reviewer account | | no reviewer |
| syllabus | | current syllabus not verified against the official source |
| published content | | no published questions or lessons |
| study helper | | switched on (needs the docs/13 safety review) |

`smoke-test.sh` checks health and readiness, the public and app pages, security headers,
http→https redirect, that a bad sign-up gets a 4xx (not a crash) and that unknown API paths
answer 404. It creates nothing. Tested on Dec 19 2026 against the production nginx config.

## 2. Code and tests (Claude can do; already green on `main`)

- [x] Backend: format, generated queries up to date, vet, all tests with the race detector (CI `backend`)
- [x] Frontend: lint with 0 warnings, type check, unit tests, build (CI `frontend`)
- [x] Browser tests on desktop and phone (CI `e2e`)
- [x] Docker images build; preflight included in the API image
- [x] Security notes and authorization matrix (docs/10)

## 3. Needs a person (cannot be done by Claude)

| ✔ | Item | Who |
|---|---|---|
| ☐ | Host chosen, server created, domain bought, DNS pointed, HTTPS working | Abhishek |
| ☐ | `deploy/.env.prod` filled with long random secrets (`openssl rand -base64 48`), only on the server | Abhishek |
| ☐ | First admin account; Abhilasha registered and granted `reviewer` | Abhishek |
| ☐ | Geotechnical syllabus outline verified against the official GATE CE source, then marked verified in Admin › Catalog | Abhilasha |
| ☐ | Region 1–3 content written and approved: lessons, 15 questions per topic, 3 cards per topic (Admin › Analytics › Content coverage) | Abhilasha + authors |
| ☐ | Any official PYQ has year and a rights note | Abhilasha |
| ☐ | Privacy policy and terms reviewed by a lawyer; support email and owner details filled in; "draft" banner removed | Abhishek + lawyer |
| ☐ | Daily off-site backup running; one restore practised on staging (docs/09) | Abhishek |
| ☐ | Uptime check on `/api/v1/health` with alerts to a phone | Abhishek |
| ☐ | Purge cron for study-helper logs (`/app/admin purge-tutor-logs 90`, weekly) | Abhishek |
| ☐ | Pilot run and review template filled; priority fixes chosen (docs/12) | Both |
| ☐ | `preflight` has no FAIL; `smoke-test.sh` all PASS | Abhishek (Claude can help read the output) |

## 4. Go / no-go

Go only when: every FAIL is fixed, section 3 is ticked (pilot items may be skipped for the
pilot release itself), and Abhilasha confirms that no unreviewed content is published.
