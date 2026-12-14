# M4 — Campus offering

_Status: **Decided.**_

## Goal

Each campus chooses which catalog programs it runs and records its rooms.

## Decided

- **Lab type must match.** Rooms and courses carry a lab type (computer,
  physics, chemistry…). The timetable places a course's lab only in a
  room of the same lab type.
- **Lab type list:** fixed in code for now (computer, physics,
  chemistry, …), like qualification types. Exact list confirmed at
  build time.
- **Rooms owner:** Timetable / Rooms Admin (campus scope).
- **Programs owner:** Courses Admin (campus scope) picks programs from
  the catalog.
- **Batch limits per campus program:** `max_students` and
  `section_count`. Each new intake uses these values. Changing them
  affects only future intakes; windows already created keep their
  numbers.

## Entities (draft)

- **CampusProgram** — campus + program + `max_students` +
  `section_count` + status (active / paused).
- **Room** — campus + name/number + type (lecture / lab) + lab type
  (required when type = lab) + capacity + status (active / inactive).

## Rules

- Campus can only offer active catalog programs.
- Room name unique within campus.
- Room type *lab* requires a lab type; type *lecture* has none.
- Capacity > 0.
- `max_students` > 0; 1 ≤ `section_count` ≤ `max_students`.

## Draft API (campus scope)

| Method | Route | Who |
|---|---|---|
| GET/POST | /campuses/{id}/programs | Courses Admin |
| PATCH/DELETE | /campuses/{id}/programs/{programId} | Courses Admin |
| GET/POST | /campuses/{id}/rooms | Timetable / Rooms Admin |
| PATCH/DELETE | /campuses/{id}/rooms/{roomId} | Timetable / Rooms Admin |

## Open questions

_None right now._
