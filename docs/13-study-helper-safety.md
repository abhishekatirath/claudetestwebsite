# 13 · Study helper (AI tutor prototype): safety and accuracy review (Days 72, 83)

## What exists now

The "Study helper" is **not an AI model**. It is a search over **published, expert-reviewed**
lessons and revision cards (PostgreSQL full-text search). It returns up to 5 matching items with
links and says so on screen. It cannot invent an answer, because it only shows text a reviewer approved.

- Off by default (`app_settings.tutor_enabled = false`); an admin switches it on in Admin › Settings.
  When off, `/tutor/ask` answers 404 `tutor_off` and the page says the helper is off.
- Questions are limited to 500 characters, need sign-in, and are logged (user, question, result ids)
  so reviewers can see what students look for and what content is missing.
- Logs are deleted after 90 days: `admin purge-tutor-logs 90` (weekly cron, docs/09).

This follows the brief: "Use an AI API only when the core learning platform is stable. The platform
must work without AI." The whole platform works with the helper off.

## Review (Day 83)

| Check | Result |
|---|---|
| Can it show unreviewed content? | No: the query filters `review_status = 'published'`. Tested. |
| Can it reveal answers to unanswered practice/test questions? | No: questions are not searched, only lessons and cards. |
| Can it claim to be official or guarantee marks? | No generated text; fixed wording on the page. |
| Personal data | Only the typed question and the user id; deleted after 90 days; mentioned in the privacy policy draft. |
| Abuse | Sign-in needed; length limit; no text is shown back to other students. |
| Accuracy | Depends entirely on reviewed content; empty results tell the student to use the Learn map. |

## Before adding a real AI model (phase 2, needs a decision by Abhishek)

1. Choose a provider and create an API key (stored only on the server).
2. Answer only from retrieved, reviewed content ("retrieval-augmented"), quote the sources, and refuse
   when nothing relevant is found.
3. Never answer an open practice/test question; detect pasted question stems and refuse.
4. Show "AI-generated, may be wrong — check the linked lesson" on every answer.
5. Abhilasha reviews a sample of 50 logged answers per week during a trial with 5–10 students.
6. Budget cap per day and per student; switch off instantly from Admin › Settings.
7. Update the privacy policy (questions are sent to the provider) before switching on.
