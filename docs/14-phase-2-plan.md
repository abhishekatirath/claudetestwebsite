# 14 · Phase 2 plan: more Civil subjects and exams (Day 84)

Status: plan only. Nothing here is built yet; each step needs Abhishek's approval.

## How a new subject is added (already supported)

1. Admin › Catalog: create the subject, optionally "copy structure from" an existing subject
   (copies chapters and topics only, never content).
2. Fill the outline, verify it against the official syllabus (record the source link, mark verified).
3. Authors write content; Abhilasha (or another subject expert) reviews (docs/11).
4. The 3D world builds one region per chapter automatically from the outline; no new code is needed
   for a new region. A new theme (colours, landmark shapes) per subject is a small frontend change.

## Suggested order (by GATE CE weight and shared foundations)

| Order | Subject | World idea (original art) | Notes |
|---|---|---|---|
| 1 | Engineering Mechanics + Strength of Materials | Workshop valley | Foundation for structures |
| 2 | Structural Analysis | Bridge city | |
| 3 | Fluid Mechanics + Hydraulics | River delta | Links to seepage in Geotech |
| 4 | Environmental Engineering | Water works and wetlands | |
| 5 | Transportation Engineering | Highway hills | |
| 6 | RCC and Steel design | Construction yard | Code-based (IS 456, IS 800): reviewer must check code edition |
| 7 | Surveying, Engineering Maths, General Aptitude | Lookout towers / library | |

## Other exams

- SSC JE (Civil): uses the **Diploma** learning level (decision D-15). Add exam, levels and its own
  syllabus version; reuse topics where they match.
- ESE / state AE exams: same pattern. Scoring rules per exam are data (marks, negative marking).

## Product items carried over

- Real AI tutor trial (docs/13), only after the pilot is stable.
- Character art and animation by a designer (current characters are simple shapes, made in code).
- Sound effects with a mute switch (vibration already exists with an on/off switch).
- Email verification and password reset (needs an email provider).
- Mobile app wrapper (PWA first; the site already works on phones).
