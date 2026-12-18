# 11 · Content guide for authors and the reviewer (Days 48–53, 63, 76–78, 82)

Audience: Abhilasha (technical reviewer, decision D-08) and anyone writing content.
Nothing technical has been written by the developers: every lesson, question, card and
interview answer in the app must come from a qualified Civil Engineering author and pass review.

## Roles

| Role | Can do | How to get it |
|---|---|---|
| author | Write and edit drafts, send them for review | An admin grants it in Admin › Users |
| reviewer | Approve, request changes, publish, unpublish | Same; Abhilasha gets reviewer |
| admin | Everything, including users, settings and the syllabus | Abhishek |

A person cannot approve their own work. Approval is blocked while the automatic checks report
errors (missing answer, unbalanced `$` in maths, empty explanation, and similar).

## Life of an item

`draft` → (author: Send for review) → `in_review` → reviewer: **Approve** or **Request changes**
(comment required) → `approved` → reviewer: **Publish** → students see it.
Unpublish needs a reason and hides it again at once. Every decision is kept in the review history.

## What to write, per topic (coverage targets shown in Admin › Analytics)

| Item | Target per topic | Notes |
|---|---|---|
| Lesson | 1 | Short: concept, key formula(s), one worked example, common mistakes |
| Practice questions | 15 | Mix of difficulty 1–5; at least 3 numeric |
| Revision cards | 3 | Formula, graph (points or log-x curve) or concept card |
| Interview questions | 2–3 per chapter | Model answer + key points the student should mention |

Writing rules:

- Use Markdown; maths in `$...$` (inline) or `$$...$$` (block), KaTeX syntax.
- Units in SI; state assumptions (e.g. γw = 9.81 kN/m³) in the question, not only in the answer.
- Every question needs an explanation that says why the answer is right **and** why the
  common wrong answers are wrong. The Mistake Library uses this.
- **Never mark a question as an official GATE previous-year question unless it is copied from the
  official paper and the year and permission/rights note are recorded.** Self-written questions
  "in GATE style" are fine but must not claim to be PYQs.
- Cite the textbook or code (IS 1498, IS 2720, IS 6403, IS 2911 …) in the explanation where useful.

## Bulk upload with CSV (Admin › Import)

Start from `content/templates/questions-template.csv`.

| Column | Values |
|---|---|
| topic | Topic slug (shown in Admin › Catalog) or id |
| type | `mcq_single`, `mcq_multi`, `numeric` |
| difficulty | 1 (easy) to 5 (hard) |
| learning_level | `btech`, `mtech` or `gate` (diploma is not used for GATE) |
| stem_md | The question in Markdown |
| option_a..option_d | MCQ options (leave empty for numeric) |
| correct | `A`, or `A;C` for multi-select |
| numeric_min / numeric_max / units | Accepted range for numeric questions |
| explanation_md | Required |

Always press **Check file** (dry run) first: it lists every problem by row and saves nothing.
The upload saves only if every row is valid. Imported questions are drafts and go through review.
The template rows fail on purpose (the topic is a placeholder), so they can never be imported by accident.

## Syllabus check (open decision D-07)

The Geotechnical outline (12 chapters, 35 topics) was drafted from the public GATE CE syllabus
structure and is **not verified**. Abhilasha: please compare it with the official GATE 2027 CE
syllabus PDF, then an admin records the source link in Admin › Catalog › Syllabus versions and
marks it verified. Only a verified version can be made current.

## Reviewer checklist (per item)

1. Is the physics/engineering correct and consistent with the cited source?
2. Is exactly the marked answer correct (and the numeric range sensible for rounding)?
3. Are units, symbols and assumptions stated?
4. Does the explanation teach, including why wrong options are wrong?
5. Is the difficulty and learning level right?
6. Is it original, or properly licensed? Is the PYQ label used only for real official questions?

## Student reports (Day 63)

Students can report a question after answering ("wrong answer", "typo", "unclear", "diagram problem", "other").
Reports appear in Admin › Reports; questions with many reports or unusual accuracy are flagged in
Admin › Analytics › Question quality. Fix by editing (a new version is kept) or unpublishing.
