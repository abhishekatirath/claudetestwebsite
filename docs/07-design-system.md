# Engineering Quest — Design System (Day 7)

Live version: run the web app and open **/design**. Code: `frontend/src/styles/index.css`
(tokens) and `frontend/src/components/` (components).

## 1. Principles

1. **Academic first, game second.** Serious layout and readable type; game
   elements (XP, levels, streaks, badges) add motivation but never crowd the
   learning content.
2. **Meaning is never colour alone.** Every coloured status also has text
   ("Correct", "Wrong", "+20 XP").
3. **Accessible by default.** WCAG 2.1 AA contrast, visible keyboard focus,
   44px touch targets, labelled form fields, skip link, one `h1` per page,
   reduced motion respected.
4. **Mobile first.** Every screen works at 360px wide; navigation moves to a
   bottom tab bar on phones.

## 2. Tokens

| Token | Value | Use |
|---|---|---|
| `brand-700` | #1d439c | Primary brand, sidebar admin background (`brand-900`) |
| `brand-600` | #2554c0 | Primary buttons, links, focus ring |
| `brand-50` | #eef4ff | Active nav item, info alerts |
| `xp-500` | #ec9a0e | XP, levels, rewards, streak flame |
| `success-600` | #138a4a | Correct answers, mastery |
| `danger-600` | #c62828 | Wrong answers, destructive actions |
| `warning-700` | #92580a | Revision due, cautions |
| `ink` / `ink-muted` / `ink-subtle` | #0f172a / #475569 / #64748b | Text levels |
| `line` / `line-strong` | #e2e8f0 / #cbd5e1 | Borders |
| `surface` / `surface-muted` / `surface-sunken` | #fff / #f6f8fb / #eef2f7 | Cards / page / wells |
| `radius-card` | 14px | Cards |

**Type:** Space Grotesk (headings, numbers on stat tiles), Inter (everything
else). Both are bundled with the app (no external font requests). Body 16px,
small text minimum 13px. Numbers use tabular figures.

Light theme only for the MVP; tokens are named so a dark theme can be added
later without touching components.

## 3. Components

| Component | File | Notes |
|---|---|---|
| Button | `ui/Button.tsx` | Variants: primary, secondary, ghost, danger, reward. Sizes sm/md/lg. `loading` disables and shows a spinner. `buttonClasses()` styles links as buttons. |
| Card, CardHeader, CardBody | `ui/Card.tsx` | Default container for missions, topics, results |
| Badge | `ui/Badge.tsx` | Tones: neutral, brand, success, danger, warning, xp; optional dot |
| ProgressBar | `ui/ProgressBar.tsx` | `role="progressbar"` with value text; tones brand/success/xp |
| Alert | `ui/Alert.tsx` | info/success/warning/danger; danger uses `role="alert"` |
| TextField | `ui/TextField.tsx` | Label, hint and error linked with `aria-describedby` |
| EmptyState, Skeleton, Spinner | `ui/` | Empty and loading states |
| XPBar | `game/XPBar.tsx` | Level square + XP progress to next level |
| StatTile | `game/StatTile.tsx` | Headline number with label (accuracy, streak) |
| PageHeader, PageContainer | `layout/PageHeader.tsx` | Consistent page titles and width |

## 4. Navigation

| Area | Layout | Desktop | Phone |
|---|---|---|---|
| Public (`/`, `/login`, `/register`, `/status`, `/design`) | `PublicLayout` | Top bar with links and Log in / Get started | Links wrap to a scrollable row |
| Student (`/app/*`) | `AppLayout` | Left sidebar (8 sections) + top bar with level, XP, streak | Bottom tab bar: Dashboard, Learn, Missions, Mistakes, Profile |
| Staff (`/admin/*`) | `AdminLayout` | Dark blue sidebar (8 sections) | Scrollable tab row |

Navigation items live in `frontend/src/app/navigation.ts`; every planned
screen already has a route (placeholder pages say which day builds them).
Login protection is added with authentication (Days 9 and 15) and admin role
checks on Day 46.
