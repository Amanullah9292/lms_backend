# M3 — Catalog (central)

_Status: **Decided** — versions yes; prerequisites and electives later._

## Goal

University keeps one catalog of programs and courses. Campuses choose
from it; they do not create their own. The Catalog Manager owns it.

## Decided

- **Curriculum versions per intake** (e.g. "BSCS 2027 scheme"). Each
  intake is tied to one version. Later changes create a new version, so
  students already joined keep their old scheme.
- **Prerequisites:** later (no grades exist yet to check them).
- **Electives:** later. Curriculum marks a course *core* or *elective*,
  but for now every section takes all courses of its semester. Student
  choice comes with the student-side work.
- **Intake version:** the admission window fixes the curriculum version
  when created (default: the program's current published version).
  Applicants see the scheme upfront.
- **Course changes after use:** only small fixes (e.g. title typo).
  Changes to hours or credits need a new course code, so old schemes
  stay the same.

## Entities (draft)

- **Program** — code (e.g. BSCS), name, degree level, duration in
  semesters, total credit hours, status (active / retired).
- **Course** — code (e.g. CS101), title, credit hours, lecture hours per
  week, lab hours per week, lab block length (e.g. 3h), lab type
  (required when lab hours > 0; see
  [04-campus-offering.md](04-campus-offering.md)), status.
- **CurriculumVersion** — program + name (e.g. "2027 scheme") + status
  (draft / published / retired) + created_at.
- **CurriculumItem** — version + semester number + course + type
  (core / elective).

## Rules

- Program code and course code unique.
- Lab hours > 0 requires lab block length and lab type.
- Once a course is in a published version, only its title/description
  may change.
- A course can belong to many programs.
- Retire instead of delete when used by any campus or student.
- A *draft* version can be edited. A *published* version cannot be
  edited; changes need a new version.
- Each program has at most one current published version for new
  intakes.
- Semester numbers in a version run 1 … program duration.

## Draft API (Catalog Manager)

| Method | Route |
|---|---|
| GET/POST | /programs |
| GET/PATCH/DELETE | /programs/{id} |
| GET/POST | /courses |
| GET/PATCH/DELETE | /courses/{id} |
| GET/POST | /programs/{id}/curricula |
| GET/PATCH | /programs/{id}/curricula/{vid} |
| PUT | /programs/{id}/curricula/{vid}/items |
| POST | /programs/{id}/curricula/{vid}/publish |

## Open questions

_None right now._
