# M5 — Calendar

_Status: **Decided — option B (thin university frame).**_

## Problem

A term needs dates: classes start/end, midterm week, finals week, result
day. Who sets them — university or each campus?

## Options

| Option | How | Trade-off |
|---|---|---|
| A — Central only | University sets all dates. | Simple, consistent. No campus flexibility. |
| **B — Central frame + campus windows** (chosen) | University sets semester start + end only. Campus sets all windows inside. | Realistic. A bit more work. |
| C — Campus only | Each campus sets its own calendar. | Inconsistent; hard reporting. |

## Decided

- **University** sets only the semester (term) start and end dates.
- **Campus** sets everything inside the term: classes period, midterm
  weeks, finals weeks, results date.
- **Who creates terms:** University Super Admin for now. A *Calendar
  Manager* university role may come later if needed.
- **Term types:** fall, spring, summer. Summer is supported; the
  university decides whether to create one.
- **Term status** changes automatically by date: *planned* → *started*
  on start date → *ended* after end date. No admin action.

## Example

- University: *Fall 2027* — Sep 1 to Jan 15.
- Lahore campus: classes Sep 1–Dec 10, midterms Oct 20–27, finals
  Dec 15–22, results Jan 10.

## Entities (draft)

- **AcademicTerm** (university) — name, type (fall / spring / summer),
  start, end, status (planned / started / ended).
- **CampusTermWindow** (campus) — campus + term + kind (classes,
  midterms, finals, results) + start + end.
- **CampusEvent** (campus, later) — campus + window + title + start + end
  (e.g. a single exam paper).

## Rules

- Campus windows must fall inside the term start/end.
- Campus events must fall inside their window.
- Term status *started* locks admission merit APIs (see
  [06-admissions.md](06-admissions.md)).

## Open questions

_None right now._
