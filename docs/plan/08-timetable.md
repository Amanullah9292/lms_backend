# M8 — Timetable

_Status: **Later.** Planned together with teachers and in-semester work
(Exams department). Needs SectionCourse and teacher data, which are not
planned yet. Owner decided: Timetable / Rooms Admin._

## Goal

App suggests a weekly schedule for all sections in a campus for a term.
Admin edits, then saves. Saved timetable stays fixed until changed.

## Inputs

- Rooms (type, capacity) — M4.
- Weekly slot grid — days + periods (e.g. Mon–Fri, 08:00–16:00, 1h
  slots, break).
- SectionCourses for the term — lecture hours/week, lab hours/week, lab
  block length — M3/M7.
- Section size — M7.

## Constraints

**Hard**
- A room holds one class per slot.
- A section attends one class per slot.
- Labs only in lab rooms; lab block is consecutive slots.
- Room capacity ≥ section size.
- (Later) teacher one class per slot.

**Soft**
- Spread a course across days.
- Few gaps in a section's day.
- No same course twice in one day (lectures).

## Approach

- v1: greedy placement + backtracking, plain Go, no new dependency.
  Place hardest items first (labs, big sections).
- Returns suggestion + list of items it could not place.
- Later option: external solver (e.g. UniTime) if v1 not enough.

## Entities (draft)

- **SlotGrid** — campus + days + periods.
- **ScheduleSuggestion** — campus + term + entries + unplaced + created_at
  (only if we store runs).
- **TimetableEntry** — campus + term + section + course + kind
  (lecture / lab) + room + day + start slot + length.

## Draft API

| Method | Route | Notes |
|---|---|---|
| GET/PUT | /campuses/{id}/slot-grid | Set grid |
| POST | /campuses/{id}/terms/{tid}/schedule-suggestions | Run solver; or GET if never stored |
| GET | /campuses/{id}/terms/{tid}/timetable | Saved timetable |
| PUT | /campuses/{id}/terms/{tid}/timetable | Save (validated against hard rules) |
| PATCH | /campuses/{id}/terms/{tid}/timetable/entries/{eid} | Change one entry |

## Open questions

1. Slot grid same for all campuses, or per campus?
2. GET (no store) or POST (store runs) for suggestions?
_(Owner decided: Timetable / Rooms Admin.)_
