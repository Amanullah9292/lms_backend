# LMS Backend — Plan

_Status: draft for discussion. Last updated: 2026-12-13._

This folder holds the project plan. One file per area. Each file lists
scope, entities, rules, draft API surface, and open questions.
Nothing here is final until marked **Decided**.

## Files

| File | Area |
|---|---|
| [01-identity.md](01-identity.md) | Sign up, login, profile, qualifications |
| [02-access.md](02-access.md) | Roles, permissions, scoped admins |
| [03-catalog.md](03-catalog.md) | Central programs, courses, curriculum |
| [04-campus-offering.md](04-campus-offering.md) | Campus picks programs, rooms |
| [05-calendar.md](05-calendar.md) | Academic terms, date windows, campus events |
| [06-admissions.md](06-admissions.md) | Admission windows, applications, status flow |
| [07-sections-enrollment.md](07-sections-enrollment.md) | Sections A/B/C, enrollment |
| [08-timetable.md](08-timetable.md) | Weekly slot grid, schedule suggestion, saved timetable — **later** |

## Build order

M1 Identity → M2 Access → M3 Catalog → M4 Campus offering → M5 Calendar →
M6 Admissions → M7 Sections & enrollment (pre-semester).

M1–M7 are decided (pre-semester scope).

Later (planned together): teachers, in-semester work owned by the Exams
department (semester advancement, section courses, repeats), M8
Timetable, exams, detailed finance, student-side and teacher-side
features.

## Progress

| Milestone | State |
|---|---|
| M1 Identity | **Built** — in memory, mock password hasher, real JWT. Real bcrypt scheduled before any DB or real users. |
| Campus module (records) | **Built** — in memory; admin fields move to M2 roles in M2-4. |
| M2 Access | **In progress** — M2-1 domain and M2-2 service + store built; M2-3 guard planned. See [02-access.md](02-access.md). |
| M3–M7 | Not started. |

## Decided

- **Roles model:** permission bundles (roles) assigned with a scope
  (university or one campus). Code checks permissions, not role names.
  To grant a role you need its grant permission in that scope. See
  [02-access.md](02-access.md).
- **Campus lifecycle:** University Super Admin adds/removes campuses.
  All other campus updates are done by that campus's Campus Admin.
- **Super Admin:** created/updated only via bootstrap.
- **Persistence:** mocks / in-memory for now (DB deferred).
- **Auth (M1):** real auth, in-memory storage. bcrypt passwords, JWT
  tokens. Details in [01-identity.md](01-identity.md).
- **Calendar:** option B — university sets only semester start/end; each
  campus sets classes, midterm, finals, results windows inside. See
  [05-calendar.md](05-calendar.md).
- **Admissions:** strict flow
  submitted → processing_completed → (deadline) waiting →
  (merit list) selected + section → accepted (= enrolled).
  Processing fee and enrollment fee marked by Finance. See
  [06-admissions.md](06-admissions.md).
- **Eligibility:** FSC or equivalent, minimum 40%, set per admission
  window.
- **Merit:** 0.40 entry test + 0.40 FSC + 0.20 matric. Ties: higher
  entry test, then higher FSC, then earlier application. Entry test marks entered by Admissions
  in batch.
- **Merit rounds:** at most 3; rounds 2–3 only if seats are free.
  Campus sets all round dates upfront. Each round
  selects into free seats; unpaid at the round's fee deadline →
  rejected, seat passes to next waiting student (same section). After
  the last round, remaining waiting → rejected.
- **Sections:** named A, B, C… Assigned at selection by merit order,
  per program. Same section for the whole degree; Admissions may move a
  student. See [07-sections-enrollment.md](07-sections-enrollment.md).

## Open questions (cross-cutting)

_None right now — see each file's own open questions._

## Research references

- Frappe Education — Program, Course, Academic Term, Program Enrollment,
  Student Group: https://docs.frappe.io/education/program-enrollment
- OpenEduCat — Odoo/PostgreSQL SIS with separate admission module:
  https://openeducat.org/features/student-information-system/
- UniTime — open-source university timetabling (constraint solver):
  https://help.unitime.org/course-timetabling
