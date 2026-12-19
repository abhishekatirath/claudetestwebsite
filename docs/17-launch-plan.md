# 17 · Launch plan (Day 90)

Status: **the software is ready for a closed pilot and, after it, a public MVP.**
The launch itself has **not** happened: it needs a server, a domain, reviewed content, a
lawyer's sign-off and pilot students. Nothing here was faked. Buying hosting and a domain is
Abhishek's step; everything else in the code is done.

## Two stages

| Stage | Who can sign up | Before it starts |
|---|---|---|
| A. Closed pilot (3 weeks) | Invite codes only (`REGISTRATION_MODE=invite`) | Release checklist (docs/16) with pilot items skipped; Region 1–3 content approved |
| B. Public MVP | Anyone (`REGISTRATION_MODE=open`) | Full release checklist; pilot fixes done; legal pages final |

## Timeline (counted from the day the server exists)

**T-7 days**
- Deploy to the server (docs/09), run `/app/preflight` and `scripts/smoke-test.sh` until clean.
- Abhilasha publishes reviewed content; check coverage in Admin › Analytics.
- Make the first admin; grant Abhilasha `reviewer`.
- Set up daily off-site backups and practise one restore.
- Uptime check on `/api/v1/health`.

**T-1 day**
- Freeze: no new features, only fixes.
- Backup taken and copied off the server.
- Create invite codes (pilot) or switch `REGISTRATION_MODE=open` in `deploy/.env.prod`, then run `docker compose ... up -d` again so the API picks it up (public launch).
- Run both checks again. Walk the demo flow (docs/15) on a phone with a real account — without demo content.

**Launch day**
- Send invites or the announcement (draft below).
- Watch every hour for the first day: uptime, `docker compose logs api | grep ERROR`, Admin › Analytics funnel, Admin › Reports.
- Keep a short notes file of every problem students report.

**First week**
- Daily: backups present, reports answered within 2 days (Abhilasha for content).
- Day 3 and day 7: funnel and returning users in Admin › Analytics; game balance (XP, levels).
- End of week: pick at most 3 fixes; ship them with the normal update steps.

## Rollback

The app is stateless; the database is the only thing to protect.

1. Problem in a new version: `git checkout <previous commit>` on the server, then
   `docker compose ... up -d --build`. Migrations only add things, so the old code still works with the newer schema in almost all cases.
2. Data damaged: `scripts/restore-db.sh <last good dump>` (asks you to type RESTORE).
3. Bad content published: Admin › Review › unpublish (history is kept).
4. Too many sign-ups / abuse: set `REGISTRATION_MODE=invite` and run `docker compose ... up -d`.

## Announcement draft (edit before sending)

> **Engineering Quest is open for GATE Civil aspirants.**
> Learn Geotechnical Engineering by exploring a game world: short lessons, practice with
> instant explanations, a Mistake Library that turns errors into wins, revision cards for
> formulas and graphs, timed tests in the GATE format and an Interview Hall.
> It is free during the pilot. We do not promise marks or ranks; we promise steady practice.
> Sign up at https://&lt;your-domain&gt; and tell us what to improve from the Report button.

(No claims about results, toppers or official partnerships may be added.)

## What success looks like (first 4 weeks, from Admin › Analytics)

| Measure | Target for the pilot |
|---|---|
| Registered → finished onboarding | 80 % |
| Onboarded → answered a question | 70 % |
| Returning (active on 2+ days in a week) | 40 % |
| Daily missions completed per active student | 2+ |
| Open content reports older than 2 days | 0 |

These are starting targets to compare against, not promises.

## After launch (phase 2, docs/14)

Other Civil Engineering subjects as new world regions, more practice sets, Interview Hall
content, and — only after a safety review — a real AI study helper.
