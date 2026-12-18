# 10 · Testing, security and performance (Days 54–57, 59)

## Automated checks (run on every push in GitHub Actions)

| Workflow | What it runs |
|---|---|
| backend | `go vet`, `go test -race ./...` against a real PostgreSQL (77 test functions: auth, catalogue, content, assessment, progress, revision, admin, interview, admin CLI) |
| frontend | ESLint, TypeScript, Vitest (screens with a fake API), production build |
| e2e | Playwright on desktop and phone sizes: sign up → onboarding → world → lesson → practice → timed test → result → achievements; checks console errors, 404s and horizontal overflow |

Run locally: see README "Tests".

## Authorization matrix (Day 55)

Checked by `backend/internal/admin/admin_test.go: TestAccessMatrix` and the module tests.

| Area | Guest | Student | Author | Reviewer | Admin |
|---|---|---|---|---|---|
| Health, exam catalogue, register, login | ✅ | ✅ | ✅ | ✅ | ✅ |
| Own profile, progress, practice, tests, missions, mistakes, cards, Interview Hall | ❌ 401 | ✅ own data only | ✅ | ✅ | ✅ |
| Report a question | ❌ | ✅ | ✅ | ✅ | ✅ |
| Write drafts (`/author/*`) | ❌ | ❌ 403 | ✅ | ✅ | ✅ |
| Review queue, approve, publish (`/review/*`) | ❌ | ❌ | ❌ | ✅ (not own work) | ✅ (not own work) |
| Users, roles, invites, settings, game rules, syllabus, import, analytics (`/admin/*`) | ❌ | ❌ | ❌ | ❌ | ✅ |

Rules from the brief and where they are enforced:

- **Answers hidden until submitted** — student question views never include the correct
  option, numeric range or explanation (`content` student view; interview model answers only after an attempt).
- **Students cannot change their own XP, marks or mastery** — no endpoint accepts them;
  they are computed server-side from answers (`progress` package).
- **No unreviewed content reaches students** — only `published` items are served; publishing needs
  an approval by a different person than the author, and automatic checks must pass.
- **Official PYQ label** — needs a year and a rights note in the database (`official_pyq_needs_year_and_rights`).
- **Secrets** — only in `.env` / `.env.prod`, both git-ignored; the API refuses to start with the placeholder secret.

Other protections: argon2id password hashing; short access tokens (15 min) plus a rotating
refresh cookie (HttpOnly, SameSite, Secure outside development) with reuse detection;
rate limits on login/register; JSON bodies reject unknown fields; all SQL is parameterised (sqlc);
admin actions are written to `audit_log`; nginx adds `X-Frame-Options`, `nosniff`, referrer and permissions headers.

Known limits (accepted for the pilot):

- A suspended user keeps a valid access token for up to 15 minutes (refresh is revoked at once).
- No Content-Security-Policy header yet; add one after the hosting domain is fixed.
- No email verification or password reset by email yet (needs an email provider account).
- A professional penetration test is recommended before the public launch.

## Responsive check (Day 56)

All new screens (Mistake Library, revision cards, Interview Hall, leaderboards, study helper,
staff area) use the same layout components; the e2e test fails on any horizontal overflow at
phone width (390 px). The 3D world has a touch joystick and a list view fallback.

## Performance (Day 57)

- Pages load lazily; the 3D world chunk (≈245 kB gzipped) is downloaded only when opened.
- Built assets are content-hashed and cached for a year by nginx; HTML is never cached.
- Database: indexes on every list/queue query (migrations 00006–00010).
- The world respects "reduce motion"; browsers stop drawing it while the tab is hidden.

## Critical bug fixes (Day 59)

Found and fixed during Days 42–80: route clash between `/admin/exams/{id}/syllabi` and the catalogue
(moved to `/admin/syllabi`), a NULL scan in the Interview Hall list, a duplicate migration column and
constraint, nginx dropping security headers inside cached locations, and phone vibration being
called before the student had tapped the page.
