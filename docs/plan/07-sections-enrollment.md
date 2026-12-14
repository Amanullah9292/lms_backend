# M7 — Sections & enrollment

_Status: **Decided** (pre-semester part). In-semester work is later._

## Scope

This file covers only what happens **before the semester**: creating
sections for an intake and placing students in them. Everything inside
the semester (advancing semesters, course runs, failed/repeat courses)
belongs to the **Exams department** and is planned later, together with
teachers.

## Goal

Selected students are placed in sections by merit. Section stays with
the student for the whole degree.

## Decided

- **Batch limits** come from campus program settings
  (`max_students`, `section_count`; see
  [04-campus-offering.md](04-campus-offering.md)).
- **Sections created automatically** for each intake: A, B, C… up to
  `section_count`.
- **Section capacity** = `max_students ÷ section_count`. Remainder seats
  go to A first, then B… Example: 100 ÷ 3 → A 34, B 33, C 33.
- Section assigned at **selection** (before the enrollment fee).
- Assignment by merit order, per program: top ranks fill A up to
  capacity, then B, and so on.
- Later merit rounds: a moved-up student takes the freed seat's
  section. Several freed seats → filled in section order by merit
  order. Students already accepted are never moved.
- Same section for the whole degree; Admissions may move a student
  later.
- *Accepted* = enrolled. On acceptance an Enrollment record becomes
  active; the person is a regular student.

## Entities (draft)

- **Section** — campus + program + intake term + name (A, B, C…) +
  capacity.
- **Enrollment** — user + program + curriculum version + campus +
  section + intake term + status (active / frozen / graduated /
  dropped).

_Later (Exams department / teachers):_ current semester number,
SectionCourse (section + term + course + teacher), semester
advancement, failed / repeat courses.

## Rules

- Section name unique per campus + program + intake term.
- Section capacity not exceeded.
- Sum of section capacities = window seats = `max_students`.
- Section moves are logged (who, when, from, to).

## Draft API

| Method | Route | Who |
|---|---|---|
| GET | /campuses/{cid}/sections?program=&intake= | Admissions |
| POST | /enrollments/{eid}/move-section | Admissions Admin |
| GET | /sections/{sid}/students | Admissions / Classes Admin |

## Open questions

_None right now._
