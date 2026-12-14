# M6 — Admissions

_Status: flow decided; some details open._

## Goal

Campus opens admission for chosen programs. Registered users apply to
one or more. Finance and Admissions move each application through a
fixed sequence of states. Seats are given by merit.

## Decided

- Strict order: an application can't skip a state.
- A processing fee is paid to apply. We record only that it was paid,
  not how.
- FSC-or-equivalent minimum (40%) is set on each admission window.
- After the apply deadline: no new applications.
- Admissions enters entry test marks by hand, in batch.
- Merit lists published automatically in **rounds**: at most 3. Rounds
  2 and 3 run only if seats are still free. The campus sets every
  round's dates upfront on the window.
- Round 1: top N on merit (N = seats) are selected, with a section.
  Others stay *waiting*.
- Selected students pay the enrollment fee before the round's
  `fee_deadline`. Finance then marks *accepted*.
- Unpaid at `fee_deadline` → *rejected* (`ENROLLMENT_FEE_NOT_PAID`).
  Freed seats go to the next *waiting* students in the next round. A
  moved-up student takes the freed seat's section.
- After the last round, remaining *waiting* → *rejected*
  (`NO_SEAT_AVAILABLE`). **Accepted = enrolled**: the person is now a
  regular student. There is no separate *enrolled* state.
- Rejected or no entry test mark: no admission for now.
- Merit and marks APIs locked once the semester status is *started*.
- **Merit list is public.** On each request the server checks the time:
  before the round's `merit_list_at` → "not published yet"; after → the
  latest published round. Public fields: rank, application number,
  name, merit %, status (selected / waiting / rejected). No CNIC, no
  separate marks.
- **One program at a time.** When a student is *accepted* in one
  program, their other open applications become *withdrawn*
  automatically (reason `ACCEPTED_ELSEWHERE`), freeing those seats.
- **Seats** = campus program `max_students`, copied onto the window when
  it is created. Sections created at the same time (see
  [07-sections-enrollment.md](07-sections-enrollment.md)).
- **Enrolled students can't apply** to a new program; they must leave
  their current program first.
- Seats freed by auto-withdraw are filled in the next merit round, the
  same as unpaid seats.
- **Automatic steps** (deadlines, rounds, auto-withdraw) run on their
  own; the mechanism (background job and/or check on read) is decided
  at build time.

## Entities (draft)

- **AdmissionWindow** — campus + program + curriculum version + term (intake) +
  `opens_at` + `apply_deadline` + rounds + seats + `min_fsc_percent`
  (default 40) + status.
- **MeritRound** — window + round number (1–3, max 3) + `merit_list_at` +
  `fee_deadline`. All set upfront by the campus.
- **Application** — user + window + status + qualification snapshot
  (matric %, FSC %) + entry test (obtained, total) + merit score +
  merit rank + section (when selected) + rejection reason + timestamps.
- **ApplicationEvent** — application + from → to + actor (user or
  `system`) + reason + time. Audit trail.

## Status flow

```
1. submitted             ← student applies (window open, FSC ≥ min)
2. processing_completed  ← Finance (processing fee received)

   ── apply_deadline (automatic) ──
   submitted            → rejected  (PROCESSING_FEE_NOT_CLEARED)
   processing_completed → waiting

   ── Admissions enters entry test marks (batch) ──

   ── round k: merit_list_at (automatic) ──
   free seats filled by next ranks → selected (+ section)
   rest                            → stay waiting

3. selected              (section assigned)
4. accepted              ← Finance (enrollment fee paid before fee_deadline)
                           = enrolled, regular student

   ── round k: fee_deadline (automatic) ──
   selected, unpaid → rejected (ENROLLMENT_FEE_NOT_PAID)
   freed seats      → next round

   ── after last round's fee_deadline (automatic) ──
   waiting → rejected (NO_SEAT_AVAILABLE)
   (later rounds skipped once all seats accepted)

withdrawn                ← student, any time before accepted
```

| Transition | Who |
|---|---|
| → submitted | Student |
| submitted → processing_completed | Finance Admin |
| submitted → rejected (fee) | System, at `apply_deadline` |
| processing_completed → waiting | System, at `apply_deadline` |
| waiting → selected | System, at each round's `merit_list_at` |
| selected → accepted | Finance Admin |
| selected → rejected (fee) | System, at round's `fee_deadline` |
| waiting → rejected (no seat) | System, after last round |
| → withdrawn | Student |
| open applications → withdrawn | System, when accepted elsewhere |

## Merit

```
merit = 0.40 × entry_test_% + 0.40 × FSC_% + 0.20 × matric_%
```

- Merit is a % out of 100. Weights fixed for now.
- Needs both Matric and FSC (or equivalent) qualifications.
- No entry test mark → not ranked → no admission.
- Ranked per window (campus + program + intake).
- **Ties:** higher entry test % wins, then higher FSC %, then the
  earlier application (first come, first served).
- Freed seats in several sections are filled in section order
  (A before C) by merit order.

## Rules

- Apply only while window open and program offered at campus.
- FSC-or-equivalent ≥ `min_fsc_percent`, checked at submit.
- One application per user per window; a user may apply to many
  windows.
- Qualifications snapshot at submit.
- Order of dates: `opens_at < apply_deadline < round1.merit_list_at <
  round1.fee_deadline < round2.merit_list_at < …`.
- Entry test marks editable only between `apply_deadline` and
  round 1 `merit_list_at`. *(Confirm.)*
- Batch marks update is all-or-nothing; response lists bad rows.
- After term status *started*: marks and merit APIs return `409`.
- Invalid transition → `409 INVALID_TRANSITION`.

## Draft API

| Method | Route | Who |
|---|---|---|
| GET/POST | /campuses/{cid}/admission-windows | Admissions Admin |
| PATCH | /campuses/{cid}/admission-windows/{wid} | Admissions Admin |
| GET | /admission-windows?status=open | Public / applicant |
| POST | /admission-windows/{wid}/applications | Applicant |
| GET | /me/applications | Applicant |
| POST | /me/applications/{aid}/withdraw | Applicant |
| GET | /campuses/{cid}/admission-windows/{wid}/applications?status= | Admissions / Finance |
| PUT | /campuses/{cid}/admission-windows/{wid}/entry-test-marks | Admissions (batch: `[{applicationId, obtained, total}]`) |
| GET | /campuses/{cid}/admission-windows/{wid}/merit-list | Public after round's `merit_list_at`; admins see full data |
| POST | /applications/{aid}/processing-fee | Finance (→ processing_completed) |
| POST | /applications/{aid}/accept | Finance (→ accepted) |

## Open questions

_None right now._
